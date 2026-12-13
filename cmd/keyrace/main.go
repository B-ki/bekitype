package main

import (
	"crypto/rand"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"keyrace/internal/game"
	"keyrace/internal/server"
	"keyrace/internal/store"
	"keyrace/web"
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func main() {
	site, admin := os.Getenv("SITE_PASSWORD"), os.Getenv("ADMIN_PASSWORD")
	if site == "" || admin == "" {
		log.Fatal("SITE_PASSWORD and ADMIN_PASSWORD must be set and non-empty")
	}
	secret := []byte(os.Getenv("SESSION_SECRET"))
	if len(secret) == 0 {
		secret = make([]byte, 32)
		if _, err := rand.Read(secret); err != nil {
			log.Fatal(err)
		}
	}
	dbPath := env("DB_PATH", "/data/keyrace.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		log.Fatalf("create db dir: %v", err)
	}
	st, err := store.Open(dbPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	hub := server.NewHub()
	g := game.New(st, time.Now, hub.OnEvent)
	static, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		log.Fatal(err)
	}
	h := server.New(server.Config{SitePassword: site, AdminPassword: admin, Secret: secret, Hub: hub}, g, st, static)
	addr := "0.0.0.0:" + env("PORT", "8080")
	log.Printf("keyrace listening on %s", addr)
	srv := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
