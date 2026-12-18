// Package frontend embeds the built web interface (frontend/dist, produced by `npm run build`).
package frontend

import "embed"

// Dist is the built frontend. It is not stored in git: build it before compiling the program.
//
//go:embed all:dist
var Dist embed.FS
