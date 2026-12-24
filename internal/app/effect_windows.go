package app

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

// effectsSupported tells whether the system can draw Mica or Acrylic behind a window (Windows 11 22H2).
func effectsSupported() bool { return w32.SupportsBackdropTypes() }

// setDark tells the system which shade of the effect to draw. Runs on the main thread.
func setDark(w *application.WebviewWindow, dark bool) {
	if hwnd := w.NativeWindow(); hwnd != nil {
		w32.SetTheme(uintptr(hwnd), dark)
	}
}
