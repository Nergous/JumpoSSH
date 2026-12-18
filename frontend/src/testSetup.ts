import { vi } from 'vitest'

// The real Wails runtime starts a polling timer when it is imported (drag handlers). The timer
// outlives the jsdom window of a finished test file and then fails with "window is not defined".
// No test needs the real runtime: they replace the shell (window.__jumpoShell) instead.
vi.mock('@wailsio/runtime', () => ({ Browser: {}, Call: {}, Clipboard: {}, Events: {}, Window: {} }))
