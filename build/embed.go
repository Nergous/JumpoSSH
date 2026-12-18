// Package build embeds the application icon. The Windows resources (icon, manifest, version
// info) in this folder are compiled separately by `go generate` in cmd/jumpossh.
package build

import _ "embed"

// AppIcon is the window icon used on Linux.
//
//go:embed appicon.png
var AppIcon []byte
