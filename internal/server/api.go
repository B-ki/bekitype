package server

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"keyrace/internal/game"
	"keyrace/internal/store"
)

type Config struct {
	SitePassword, AdminPassword string
	Secret                      []byte
	Hub                         *Hub // optional; must be the one wired to game.New's onChange
}

type server struct {
	cfg Config
	g   *game.Game
	st  *store.Store
	hub *Hub
}

type RoundState struct {
	ID        int64         `json:"id"`
	Number    int64         `json:"number"`
	Settings  game.Settings `json:"settings"`
	Status    string        `json:"status"`
	EndsAt    int64         `json:"endsAt"`
	ServerNow int64         `json:"serverNow"`
}

func toState(r *game.Round, now time.Time) RoundState {
	if r == nil {
		return RoundState{Status: "none", ServerNow: now.UnixMilli()}
	}
	return RoundState{ID: r.ID, Number: r.Number, Settings: r.Settings, Status: r.Status,
		EndsAt: r.EndsAt.UnixMilli(), ServerNow: now.UnixMilli()}
}

func New(cfg Config, g *game.Game, st *store.Store, static fs.FS) http.Handler {
	s := &server{cfg: cfg, g: g, st: st, hub: cfg.Hub}
	if s.hub == nil {
		s.hub = NewHub()
	}
	s.hub.g.Store(g)
	s.hub.initial = func() []any {
		cur := g.Current()
		out := []any{map[string]any{"type": "round", "round": toState(cur, time.Now())}}
		if cur != nil {
			if m := s.hub.leaderboardMsg(cur.ID); m != nil {
				out = append(out, m)
			}
		}
		return out
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/login", s.login)
	mux.HandleFunc("POST /api/join", s.needSite(s.join))
	mux.HandleFunc("GET /api/me", s.needSite(s.me))
	mux.HandleFunc("GET /api/round", s.needSite(s.round))
	mux.HandleFunc("GET /api/rounds", s.needSite(s.rounds))
	mux.HandleFunc("GET /api/rounds/{id}/leaderboard", s.needSite(s.leaderboard))
	mux.HandleFunc("POST /api/runs", s.needSite(s.runs))
	mux.HandleFunc("POST /api/admin/login", s.needSite(s.adminLogin))
	mux.HandleFunc("POST /api/admin/rounds", s.needAdmin(s.startRound))
	mux.HandleFunc("POST /api/admin/rounds/stop", s.needAdmin(s.stopRound))
	mux.HandleFunc("GET /api/admin/players", s.needAdmin(s.players))
	mux.HandleFunc("POST /api/admin/players/{id}/hide", s.needAdmin(s.setHidden(true)))
	mux.HandleFunc("POST /api/admin/players/{id}/unhide", s.needAdmin(s.setHidden(false)))
	mux.HandleFunc("GET /ws", s.needSite(s.hub.Handle))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { writeErr(w, 404, "not found") })
	mux.Handle("/", spa(static))
	return mux
}

func spa(static fs.FS) http.Handler {
	files := http.FileServerFS(static)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name != "" {
			if fi, err := fs.Stat(static, name); err == nil && !fi.IsDir() {
				files.ServeHTTP(w, r)
				return
			}
		}
		b, err := fs.ReadFile(static, "index.html")
		if err != nil {
			http.Error(w, "frontend not built", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(b)
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(v); err != nil {
		writeErr(w, http.StatusBadRequest, "bad json")
		return false
	}
	return true
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	var b struct{ Password string }
	if !readJSON(w, r, &b) {
		return
	}
	ss := s.session(r)
	switch {
	case passwordOK(b.Password, s.cfg.AdminPassword):
		ss.Site, ss.Admin = true, true
	case passwordOK(b.Password, s.cfg.SitePassword):
		ss.Site = true
	default:
		writeErr(w, http.StatusUnauthorized, "wrong password")
		return
	}
	s.setSession(w, ss)
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) adminLogin(w http.ResponseWriter, r *http.Request) {
	var b struct{ Password string }
	if !readJSON(w, r, &b) {
		return
	}
	if !passwordOK(b.Password, s.cfg.AdminPassword) {
		writeErr(w, http.StatusUnauthorized, "wrong password")
		return
	}
	ss := s.session(r)
	ss.Admin = true
	s.setSession(w, ss)
	w.WriteHeader(http.StatusNoContent)
}

func validPseudo(p string) bool {
	n := utf8.RuneCountInString(p)
	if n < 1 || n > 20 {
		return false
	}
	return strings.IndexFunc(p, unicode.IsControl) < 0
}

func (s *server) join(w http.ResponseWriter, r *http.Request) {
	var b struct{ Pseudo string }
	if !readJSON(w, r, &b) {
		return
	}
	p := strings.TrimSpace(b.Pseudo)
	if !validPseudo(p) {
		writeErr(w, http.StatusBadRequest, "pseudo must be 1 to 20 characters, no control characters")
		return
	}
	pl, err := s.st.UpsertPlayer(p)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	ss := s.session(r)
	ss.Pid = pl.ID
	s.setSession(w, ss)
	writeJSON(w, http.StatusOK, map[string]any{"playerId": pl.ID, "pseudo": pl.Pseudo})
}

func (s *server) me(w http.ResponseWriter, r *http.Request) {
	ss := s.session(r)
	out := map[string]any{"admin": ss.Admin}
	if ss.Pid != 0 {
		if pl, err := s.st.PlayerByID(ss.Pid); err == nil {
			out["playerId"], out["pseudo"] = pl.ID, pl.Pseudo
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) round(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, toState(s.g.Current(), time.Now()))
}

func (s *server) rounds(w http.ResponseWriter, r *http.Request) {
	rs, err := s.st.Rounds()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	now := time.Now()
	out := make([]RoundState, 0, len(rs))
	for i := range rs {
		out = append(out, toState(&rs[i], now))
	}
	writeJSON(w, http.StatusOK, out)
}

func pathID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil
}

func (s *server) leaderboard(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "bad id")
		return
	}
	es, err := s.g.Leaderboard(id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	if es == nil {
		es = []game.BestRun{}
	}
	writeJSON(w, http.StatusOK, es)
}

func (s *server) runs(w http.ResponseWriter, r *http.Request) {
	var b struct {
		RoundID      int64 `json:"roundId"`
		CorrectChars int   `json:"correctChars"`
		TypedChars   int   `json:"typedChars"`
		DurationMs   int64 `json:"durationMs"`
		CutByBell    bool  `json:"cutByBell"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	pid := s.session(r).Pid
	if pid == 0 {
		writeErr(w, http.StatusForbidden, "join first")
		return
	}
	if _, err := s.st.PlayerByID(pid); errors.Is(err, sql.ErrNoRows) {
		writeErr(w, http.StatusForbidden, "join first")
		return
	}
	sc, err := s.g.SubmitRun(pid, game.RunInput{RoundID: b.RoundID, CorrectChars: b.CorrectChars,
		TypedChars: b.TypedChars, DurationMs: b.DurationMs, CutByBell: b.CutByBell})
	if err != nil {
		code := http.StatusBadRequest
		if !isRejection(err) {
			code = http.StatusInternalServerError
			err = errors.New("internal error")
		}
		writeErr(w, code, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{"wpm": sc.WPM, "accuracy": sc.Accuracy})
}

func isRejection(err error) bool {
	for _, e := range []error{game.ErrNoRound, game.ErrRoundOver, game.ErrTooShort,
		game.ErrTooLong, game.ErrTooFast, game.ErrBadInput} {
		if errors.Is(err, e) {
			return true
		}
	}
	return false
}

func (s *server) startRound(w http.ResponseWriter, r *http.Request) {
	var st game.Settings
	if !readJSON(w, r, &st) {
		return
	}
	rd, err := s.g.Start(st)
	switch {
	case errors.Is(err, game.ErrRoundRunning):
		writeErr(w, http.StatusConflict, err.Error())
	case err != nil && st.Validate() != nil:
		writeErr(w, http.StatusBadRequest, err.Error())
	case err != nil:
		writeErr(w, http.StatusInternalServerError, "internal error")
	default:
		writeJSON(w, http.StatusOK, toState(&rd, time.Now()))
	}
}

func (s *server) stopRound(w http.ResponseWriter, r *http.Request) {
	rd, err := s.g.Stop()
	switch {
	case errors.Is(err, game.ErrNoRunningRound):
		writeErr(w, http.StatusConflict, err.Error())
	case err != nil:
		writeErr(w, http.StatusInternalServerError, "internal error")
	default:
		writeJSON(w, http.StatusOK, toState(&rd, time.Now()))
	}
}

func (s *server) players(w http.ResponseWriter, r *http.Request) {
	ps, err := s.st.Players()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	type row struct {
		ID     int64  `json:"id"`
		Pseudo string `json:"pseudo"`
		Hidden bool   `json:"hidden"`
	}
	out := make([]row, 0, len(ps))
	for _, p := range ps {
		out = append(out, row{p.ID, p.Pseudo, p.Hidden})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) setHidden(hidden bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(r)
		if !ok {
			writeErr(w, http.StatusBadRequest, "bad id")
			return
		}
		if err := s.g.SetHidden(id, hidden); err != nil {
			writeErr(w, http.StatusInternalServerError, "internal error")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
