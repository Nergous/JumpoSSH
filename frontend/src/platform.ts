/** Only Windows gets the custom title bar (see main.go): on Linux the window manager draws the frame. */
export const hasCustomTitleBar = /Windows/i.test(navigator.userAgent)

if (!hasCustomTitleBar) document.documentElement.style.setProperty('--titlebar-h', '0px')
