import { describe, expect, it } from 'vitest'
import { HOTKEYS } from '../models/hotkeys'
import { messages } from './locales'

function flatten(obj: object, prefix = ''): Record<string, string> {
  const out: Record<string, string> = {}
  for (const [k, v] of Object.entries(obj)) {
    const key = prefix ? `${prefix}.${k}` : k
    if (typeof v === 'string') out[key] = v
    else Object.assign(out, flatten(v as object, key))
  }
  return out
}

// The keys and parameters of every language are compared in messages.test.ts.
describe('hotkey messages', () => {
  const en = flatten(messages.en.keys)
  const ru = flatten(messages.ru.keys)

  it('describe every registered action', () => {
    for (const def of HOTKEYS) {
      expect(def.label.startsWith('keys.'), def.id).toBe(true)
      const path = def.label.slice('keys.'.length)
      expect(en[path], def.id).toBeTruthy()
      expect(ru[path], def.id).toBeTruthy()
    }
  })
})
