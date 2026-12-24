//go:build !windows

package app

// effectsSupported: window managers differ too much in how they treat a transparent window.
func effectsSupported() bool { return false }
