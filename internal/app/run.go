package app

import (
	"io/fs"
	"os"
	"path/filepath"
	goruntime "runtime"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

// webviewDataDir keeps WebView2 profile data out of the program folder.
func webviewDataDir() string {
	base, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(base, "jumpossh", "webview")
}

// Run opens the application window and blocks until it is closed. assets is the built
// frontend (it must contain index.html) and icon the window icon used on Linux.
func Run(assets fs.FS, icon []byte) error {
	// Only Windows gets the custom title bar: on Linux window managers (Wayland, tiling) a
	// frameless window would lose resizing and native behaviour.
	frameless := goruntime.GOOS == "windows"
	app := NewApp()
	return wails.Run(&options.App{
		Title:     "JumpoSSH",
		Width:     1180,
		Height:    740,
		MinWidth:  760,
		MinHeight: 480,

		// On Windows the frontend draws its own title bar (components/TitleBar.vue).
		Frameless: frameless,
		// Shown from OnDomReady, once the page has painted its colour theme (no flash).
		StartHidden: true,

		BackgroundColour: &options.RGBA{R: 241, G: 243, B: 247, A: 255},
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup:        app.startup,
		OnDomReady:       app.domReady,
		OnShutdown:       app.shutdown,
		OnBeforeClose:    app.beforeClose,
		Bind:             []interface{}{app},
		// One program per user: a second start (or a jumpossh:// link) goes to the running one,
		// so two windows never write the same settings file.
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId:               singleInstanceID,
			OnSecondInstanceLaunch: app.onSecondLaunch,
		},
		// Files dropped on the SFTP panel arrive with their full paths (CSS: --wails-drop-target).
		DragAndDrop: &options.DragAndDrop{EnableFileDrop: true},
		Windows: &windows.Options{
			WebviewUserDataPath: webviewDataDir(),
		},
		Linux: &linux.Options{
			Icon:        icon,
			ProgramName: "jumpossh",
		},
	})
}
