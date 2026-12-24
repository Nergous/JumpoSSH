//go:build !windows

package app

import "github.com/wailsapp/wails/v3/pkg/application"

// effectsSupported: window managers differ too much in how they treat a transparent window.
func effectsSupported() bool { return false }

func setDark(*application.WebviewWindow, bool) {}
