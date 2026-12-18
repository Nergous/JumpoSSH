// Applies the saved colour theme before first paint (key in sync with src/themes.ts). External file: the CSP forbids inline scripts.
try { document.documentElement.dataset.theme = localStorage.getItem("jumpossh.theme") || "light"; } catch (_) {}
