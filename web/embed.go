package web

import "embed"

// Dist holds the Vite build output; only .gitkeep is committed.
//
//go:embed all:dist
var Dist embed.FS
