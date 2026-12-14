package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/coder/websocket"

	"keyrace/internal/game"
	"keyrace/internal/store"
)

type env struct {
	ts *httptest.Server
	st *store.Store
}

func setup(t *testing.T, static fstest.MapFS) *env {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	hub := NewHub()
	g := game.New(st, time.Now, hub.OnEvent)
	h := New(Config{SitePassword: "site", AdminPassword: "adm", Secret: []byte("s3cret"), Hub: hub}, g, st, static)
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	return &env{ts, st}
}

func (e *env) client() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar}
}

func (e *env) do(t *testing.T, c *http.Client, method, path string, body any) (*http.Response, []byte) {
	t.Helper()
	var rd bytes.Buffer
	if body != nil {
		json.NewEncoder(&rd).Encode(body)
	}
	req, _ := http.NewRequest(method, e.ts.URL+path, &rd)
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out bytes.Buffer
	out.ReadFrom(resp.Body)
	return resp, out.Bytes()
}

func (e *env) login(t *testing.T, c *http.Client, pw string) {
	t.Helper()
	if r, _ := e.do(t, c, "POST", "/api/login", map[string]string{"password": pw}); r.StatusCode != 204 {
		t.Fatalf("login status %d", r.StatusCode)
	}
}

var settings = game.Settings{Lang: "en", Content: "words", RoundSeconds: 60, RunMode: "time", RunValue: 10}

func TestApiNeedsSiteCookie(t *testing.T) {
	e := setup(t, nil)
	c := e.client()
	if r, _ := e.do(t, c, "GET", "/api/round", nil); r.StatusCode != 401 {
		t.Fatalf("got %d", r.StatusCode)
	}
	e.login(t, c, "site")
	r, b := e.do(t, c, "GET", "/api/round", nil)
	if r.StatusCode != 200 || !strings.Contains(string(b), `"status":"none"`) {
		t.Fatalf("got %d %s", r.StatusCode, b)
	}
}

func TestWrongPasswordRejected(t *testing.T) {
	e := setup(t, nil)
	if r, _ := e.do(t, e.client(), "POST", "/api/login", map[string]string{"password": "nope"}); r.StatusCode != 401 {
		t.Fatalf("got %d", r.StatusCode)
	}
}

func TestForgedCookieRejected(t *testing.T) {
	e := setup(t, nil)
	req, _ := http.NewRequest("GET", e.ts.URL+"/api/round", nil)
	req.AddCookie(&http.Cookie{Name: "kr", Value: "eyJzaXRlIjp0cnVlfQ.AAAA"})
	resp, _ := http.DefaultClient.Do(req)
	if resp.StatusCode != 401 {
		t.Fatalf("got %d", resp.StatusCode)
	}
}

func TestAdminRoutesNeedAdmin(t *testing.T) {
	e := setup(t, nil)
	c := e.client()
	e.login(t, c, "site")
	if r, _ := e.do(t, c, "POST", "/api/admin/rounds", settings); r.StatusCode != 403 {
		t.Fatalf("got %d", r.StatusCode)
	}
	if r, _ := e.do(t, c, "POST", "/api/admin/login", map[string]string{"password": "site"}); r.StatusCode != 401 {
		t.Fatalf("admin login with site pw: %d", r.StatusCode)
	}
	if r, _ := e.do(t, c, "POST", "/api/admin/login", map[string]string{"password": "adm"}); r.StatusCode != 204 {
		t.Fatalf("admin login: %d", r.StatusCode)
	}
	if r, _ := e.do(t, c, "POST", "/api/admin/rounds", settings); r.StatusCode != 200 {
		t.Fatalf("start: %d", r.StatusCode)
	}
	if r, _ := e.do(t, c, "POST", "/api/admin/rounds", settings); r.StatusCode != 409 {
		t.Fatalf("second start: %d", r.StatusCode)
	}
	bad := settings
	bad.RoundSeconds = 1
	if r, _ := e.do(t, c, "POST", "/api/admin/rounds/stop", nil); r.StatusCode != 200 {
		t.Fatalf("stop: %d", r.StatusCode)
	}
	if r, _ := e.do(t, c, "POST", "/api/admin/rounds/stop", nil); r.StatusCode != 409 {
		t.Fatalf("stop again: %d", r.StatusCode)
	}
	if r, _ := e.do(t, c, "POST", "/api/admin/rounds", bad); r.StatusCode != 400 {
		t.Fatalf("bad settings: %d", r.StatusCode)
	}
}

func TestJoinRejectsBadPseudo(t *testing.T) {
	e := setup(t, nil)
	c := e.client()
	e.login(t, c, "site")
	for _, p := range []string{"", "   ", strings.Repeat("a", 21), "a\x00b"} {
		if r, _ := e.do(t, c, "POST", "/api/join", map[string]string{"pseudo": p}); r.StatusCode != 400 {
			t.Errorf("pseudo %q: got %d", p, r.StatusCode)
		}
	}
	if r, _ := e.do(t, c, "POST", "/api/join", map[string]string{"pseudo": strings.Repeat("e", 20)}); r.StatusCode != 200 {
		t.Errorf("20 runes rejected: %d", r.StatusCode)
	}
}

func TestJoinExistingPseudoReturnsSamePlayer(t *testing.T) {
	e := setup(t, nil)
	ids := map[int64]bool{}
	for i := 0; i < 2; i++ {
		c := e.client()
		e.login(t, c, "site")
		_, b := e.do(t, c, "POST", "/api/join", map[string]string{"pseudo": " Bob "})
		var j struct {
			PlayerID int64
			Pseudo   string
		}
		json.Unmarshal(b, &j)
		if j.Pseudo != "Bob" {
			t.Fatalf("pseudo %q", j.Pseudo)
		}
		ids[j.PlayerID] = true
		_, me := e.do(t, c, "GET", "/api/me", nil)
		if !strings.Contains(string(me), `"pseudo":"Bob"`) {
			t.Fatalf("me %s", me)
		}
	}
	if len(ids) != 1 {
		t.Fatalf("ids %v", ids)
	}
}

func TestRunFlow(t *testing.T) {
	e := setup(t, nil)
	adm, pl := e.client(), e.client()
	e.login(t, adm, "adm") // admin password also grants site access
	e.login(t, pl, "site")
	_, b := e.do(t, adm, "POST", "/api/admin/rounds", settings)
	var rs RoundState
	json.Unmarshal(b, &rs)
	run := map[string]any{"roundId": rs.ID, "correctChars": 50, "typedChars": 52, "durationMs": 10000}
	if r, _ := e.do(t, pl, "POST", "/api/runs", run); r.StatusCode != 403 {
		t.Fatalf("run before join: %d", r.StatusCode)
	}
	e.do(t, pl, "POST", "/api/join", map[string]string{"pseudo": "ann"})
	r, b := e.do(t, pl, "POST", "/api/runs", run)
	if r.StatusCode != 200 || !strings.Contains(string(b), `"wpm":60`) {
		t.Fatalf("run: %d %s", r.StatusCode, b)
	}
	run["roundId"] = 999
	if r, b := e.do(t, pl, "POST", "/api/runs", run); r.StatusCode != 400 || !strings.Contains(string(b), `"error"`) {
		t.Fatalf("bad round: %d %s", r.StatusCode, b)
	}
	_, b = e.do(t, pl, "GET", "/api/rounds/"+itoa(rs.ID)+"/leaderboard", nil)
	var es []map[string]any
	json.Unmarshal(b, &es)
	if len(es) != 1 || es[0]["pseudo"] != "ann" {
		t.Fatalf("leaderboard %s", b)
	}
	_, b = e.do(t, pl, "GET", "/api/rounds", nil)
	if !strings.HasPrefix(string(b), "[{") {
		t.Fatalf("rounds %s", b)
	}
}

func itoa(i int64) string { b, _ := json.Marshal(i); return string(b) }

func TestWsReceivesRoundOnStart(t *testing.T) {
	e := setup(t, nil)
	adm := e.client()
	e.login(t, adm, "adm")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	hdr := http.Header{}
	for _, ck := range adm.Jar.Cookies(mustURL(e.ts.URL)) {
		hdr.Add("Cookie", ck.String())
	}
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(e.ts.URL, "http")+"/ws", &websocket.DialOptions{HTTPHeader: hdr})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	read := func() map[string]any {
		_, b, err := conn.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		json.Unmarshal(b, &m)
		return m
	}
	if m := read(); m["type"] != "round" || m["round"].(map[string]any)["status"] != "none" {
		t.Fatalf("initial %v", m)
	}
	e.do(t, adm, "POST", "/api/admin/rounds", settings)
	m := read()
	if m["type"] != "round" || m["round"].(map[string]any)["status"] != "running" {
		t.Fatalf("got %v", m)
	}
}

func TestWsNeedsCookie(t *testing.T) {
	e := setup(t, nil)
	if r, _ := e.do(t, e.client(), "GET", "/ws", nil); r.StatusCode != 401 {
		t.Fatalf("got %d", r.StatusCode)
	}
}

func TestStatic(t *testing.T) {
	e := setup(t, nil)
	c := e.client()
	if r, b := e.do(t, c, "GET", "/", nil); r.StatusCode != 503 || !strings.Contains(string(b), "frontend not built") {
		t.Fatalf("no index: %d %s", r.StatusCode, b)
	}
	e = setup(t, fstest.MapFS{"index.html": {Data: []byte("INDEX")}, "a.js": {Data: []byte("JS")}})
	for path, want := range map[string]string{"/": "INDEX", "/play/x": "INDEX", "/a.js": "JS"} {
		if r, b := e.do(t, c, "GET", path, nil); r.StatusCode != 200 || string(b) != want {
			t.Errorf("%s: %d %q", path, r.StatusCode, b)
		}
	}
}

func TestLeaderboardCoalesced(t *testing.T) {
	h := NewHub()
	st, _ := store.Open(":memory:")
	g := game.New(st, time.Now, h.OnEvent)
	h.g.Store(g)
	c := &client{send: make(chan []byte, 32)}
	h.clients[c] = struct{}{}
	for i := 0; i < 20; i++ {
		h.OnEvent(game.Event{Kind: "leaderboard", RoundID: 1})
	}
	time.Sleep(700 * time.Millisecond)
	if n := len(c.send); n != 2 { // one immediate, one trailing
		t.Fatalf("got %d pushes", n)
	}
}

func mustURL(s string) *url.URL { u, _ := url.Parse(s); return u }
