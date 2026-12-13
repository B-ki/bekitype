package server

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

const cookieName = "kr"

type session struct {
	Site  bool  `json:"site"`
	Pid   int64 `json:"pid"`
	Admin bool  `json:"admin"`
}

func (s *server) sign(payload []byte) string {
	m := hmac.New(sha256.New, s.cfg.Secret)
	m.Write(payload)
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func (s *server) setSession(w http.ResponseWriter, ss session) {
	b, _ := json.Marshal(ss)
	v := base64.RawURLEncoding.EncodeToString(b) + "." + s.sign(b)
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: v, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Expires: time.Now().Add(7 * 24 * time.Hour)})
}

// session returns the verified cookie content; zero value if absent or forged.
func (s *server) session(r *http.Request) session {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return session{}
	}
	p, sig, ok := strings.Cut(c.Value, ".")
	if !ok {
		return session{}
	}
	b, err := base64.RawURLEncoding.DecodeString(p)
	if err != nil {
		return session{}
	}
	got, err := base64.RawURLEncoding.DecodeString(sig)
	if err != nil {
		return session{}
	}
	want, _ := base64.RawURLEncoding.DecodeString(s.sign(b))
	if !hmac.Equal(got, want) {
		return session{}
	}
	var ss session
	if json.Unmarshal(b, &ss) != nil {
		return session{}
	}
	return ss
}

func passwordOK(got, want string) bool {
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

func (s *server) needSite(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.session(r).Site {
			writeErr(w, http.StatusUnauthorized, "site password required")
			return
		}
		h(w, r)
	}
}

func (s *server) needAdmin(h http.HandlerFunc) http.HandlerFunc {
	return s.needSite(func(w http.ResponseWriter, r *http.Request) {
		if !s.session(r).Admin {
			writeErr(w, http.StatusForbidden, "admin required")
			return
		}
		h(w, r)
	})
}
