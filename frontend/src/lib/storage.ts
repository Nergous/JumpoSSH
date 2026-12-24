// localStorage helpers: the storage can be missing or full (private mode, quota), and a value
// kept there is only a convenience, so every failure degrades to "not saved".

export function readText(key: string): string | null {
  try {
    return localStorage.getItem(key)
  } catch {
    return null
  }
}

export function writeText(key: string, value: string): void {
  try {
    localStorage.setItem(key, value)
  } catch {
    /* kept for this run only */
  }
}

export function removeKey(key: string): void {
  try {
    localStorage.removeItem(key)
  } catch {
    /* nothing to do */
  }
}

/** Boolean preference stored as "1" / "0"; `fallback` when it was never saved. */
export function readFlag(key: string, fallback: boolean): boolean {
  const v = readText(key)
  return v === null ? fallback : v === '1'
}

export function writeFlag(key: string, value: boolean): void {
  writeText(key, value ? '1' : '0')
}

/** Parsed JSON, or null when missing or broken. */
export function readJson(key: string): unknown {
  const text = readText(key)
  if (text === null) return null
  try {
    return JSON.parse(text) as unknown
  } catch {
    return null
  }
}

export function writeJson(key: string, value: unknown): void {
  writeText(key, JSON.stringify(value))
}
