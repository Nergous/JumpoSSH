/**
 * Which window this page is. The first window ("main") is the whole program: servers, settings, updates,
 * the restore question. A tab taken out of it lives in a window of its own; Go opens it as `/?w=w-1` and the
 * name tells the two roles apart. Every window receives every Go event, so it also tells whose drops
 * and prompts are whose.
 */
export const windowName: string = new URLSearchParams(location.search).get('w') ?? ''

/** True for the window the program started with. */
export const isMainWindow: boolean = windowName === ''

/** The name Go uses for this window ("main" for the first one). */
export const ownWindow: string = windowName || 'main'
