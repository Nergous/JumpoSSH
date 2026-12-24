import { beforeEach, describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'

const mocks = vi.hoisted(() => ({
  blobs: new Map<string, Blob>(),
  windowEffect: vi.fn(async () => ({ supported: true, active: '', chosen: '' })),
  setWindowEffect: vi.fn(async (_e: string) => {}),
}))
vi.mock('../api', () => ({ api: { windowEffect: mocks.windowEffect, setWindowEffect: mocks.setWindowEffect }, errorText: String, onEvent: () => () => {} }))
vi.mock('../lib/blobStore', () => ({
  putBlob: async (k: string, b: Blob) => void mocks.blobs.set(k, b),
  getBlob: async (k: string) => mocks.blobs.get(k) ?? null,
  deleteBlob: async (k: string) => void mocks.blobs.delete(k),
}))
vi.mock('../lib/picture', () => ({
  preparePicture: async (b: Blob) => {
    if (!b.type.startsWith('image/')) throw new Error('no picture')
    return b
  },
}))

import { cleanAppearances, COVER, fitSize, PLAIN, xtermTheme } from '../models/appearance'
import { TERM_THEMES } from '../models/themes'
import { APPEARANCE_KEY, useAppearance } from './useAppearance'
import { useTheme } from './useTheme'

const look = useAppearance()
const { setTheme } = useTheme()
const png = () => new Blob(['x'], { type: 'image/png' })

beforeEach(async () => {
  URL.createObjectURL = vi.fn(() => `blob:${Math.random()}`)
  URL.revokeObjectURL = vi.fn()
  setTheme('dark')
  await look.removePicture()
  look.set({ ...PLAIN })
  await nextTick()
})

describe('models/appearance', () => {
  it('repairs what was saved', () => {
    const all = cleanAppearances({ dark: { image: 5, cover: 3, blur: 'x', glow: 1, smooth: true }, other: {} })
    expect(all.dark).toEqual({ image: 5, cover: COVER.min, blur: PLAIN.blur, glass: PLAIN.glass, smooth: true, glow: false, trail: false })
    expect(all.light).toEqual(PLAIN)
    expect(cleanAppearances(null).nord).toEqual(PLAIN)
  })
  it('changes the xterm theme only where it has to', () => {
    const base = TERM_THEMES.dark
    expect(xtermTheme(base, false, false)).toEqual(base)
    expect(xtermTheme(base, true, false)).toEqual({ ...base, background: '#16181d00' })
    expect(xtermTheme(base, false, true)).toMatchObject({ background: '#16181d', cursor: '#16181d', cursorAccent: '#d8dce4' })
  })
  it('makes large pictures smaller, never larger', () => {
    expect(fitSize(5120, 1000)).toEqual({ width: 2560, height: 500 })
    expect(fitSize(300, 200)).toEqual({ width: 300, height: 200 })
  })
})

describe('useAppearance', () => {
  it('a picture belongs to its theme', async () => {
    expect(look.seeThrough.value).toBe(false)
    await look.setPicture(png())
    await vi.waitFor(() => expect(look.picture.value).not.toBe(''))
    expect(look.termTheme.value.background).toBe('#16181d00')
    expect(document.documentElement.hasAttribute('data-see-through')).toBe(true)
    setTheme('light')
    await vi.waitFor(() => expect(look.picture.value).toBe(''))
    expect(look.termTheme.value).toEqual(TERM_THEMES.light)
    setTheme('dark')
    await vi.waitFor(() => expect(look.picture.value).not.toBe(''))
    await look.removePicture()
    await vi.waitFor(() => expect(look.seeThrough.value).toBe(false))
    expect(mocks.blobs.size).toBe(0)
  })

  it('a file that is no picture changes nothing', async () => {
    await expect(look.setPicture(new Blob(['x'], { type: 'text/plain' }))).rejects.toThrow()
    expect(look.current.value.image).toBe(0)
  })

  it('follows another window', () => {
    const off = look.listen()
    localStorage.setItem(APPEARANCE_KEY, JSON.stringify({ dark: { glow: true } }))
    window.dispatchEvent(new StorageEvent('storage', { key: APPEARANCE_KEY }))
    expect(look.current.value.glow).toBe(true)
    off()
  })

  it('an effect of the window shows through as well', async () => {
    mocks.windowEffect.mockResolvedValue({ supported: true, active: 'mica', chosen: 'acrylic' })
    await look.setEffect('acrylic', 'failed')
    expect(mocks.setWindowEffect).toHaveBeenCalledWith('acrylic')
    expect(look.seeThrough.value).toBe(true)
    mocks.windowEffect.mockResolvedValue({ supported: true, active: '', chosen: '' })
    await look.setEffect('', 'failed')
  })
})
