// Command jumpossh is the JumpoSSH desktop application: an SSH client with jump-host routes.
package main

import (
	"log"
	"os"

	"jumpossh/build"
	"jumpossh/frontend"
	"jumpossh/internal/app"
)

// The icon, manifest and version info are compiled into rsrc_windows_amd64.syso. It is a
// build artifact (not checked in): installer/build-installer.ps1 runs `go generate` for it,
// and a plain `go build` without it just produces an exe without an icon.
//
//go:generate go run github.com/josephspurrier/goversioninfo/cmd/goversioninfo@v1.7.0 -64 -icon=../../build/windows/icon.ico -manifest=../../build/windows/app.manifest -o rsrc_windows_amd64.syso ../../build/windows/versioninfo.json

func main() {
	// The uninstaller calls this to delete the passwords the program saved.
	if len(os.Args) > 1 && os.Args[1] == "--purge-secrets" {
		if err := app.PurgeSecrets(); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := app.Run(frontend.Dist, build.AppIcon); err != nil {
		log.Fatal(err)
	}
}
