import { afterEach, describe, expect, it, vi } from 'vitest'
import { isOpenableUrl, openExternal, openLink } from './termLinks'

describe('isOpenableUrl', () => {
  it('accepts http and https addresses', () => {
    expect(isOpenableUrl('http://example.com')).toBe(true)
    expect(isOpenableUrl('https://example.com/a/b?c=1#d')).toBe(true)
    expect(isOpenableUrl('HTTPS://EXAMPLE.COM')).toBe(true)
    expect(isOpenableUrl('http://10.0.0.1:8080/x')).toBe(true)
  })

  it('refuses every other scheme', () => {
    for (const url of [
      'javascript:alert(1)',
      'file:///C:/Windows/System32/calc.exe',
      'ftp://example.com',
      'ssh://user@host',
      'data:text/html,<b>x</b>',
      'vbscript:msgbox(1)',
      'mailto:a@b.c',
      'wails://wails/index.html',
    ]) {
      expect(isOpenableUrl(url), url).toBe(false)
    }
  })

  it('refuses text that is not an absolute web address', () => {
    for (const url of ['', 'example.com', '//example.com', 'http:/example.com', 'http://', ' https://example.com', 'xhttp://example.com']) {
      expect(isOpenableUrl(url), JSON.stringify(url)).toBe(false)
    }
  })
})

describe('openLink', () => {
  const click = (mods: { ctrlKey?: boolean; metaKey?: boolean } = {}) => ({ ctrlKey: false, metaKey: false, ...mods })

  it('opens an http(s) address only on Ctrl+click', () => {
    const open = vi.fn()
    expect(openLink(click(), 'https://example.com', open)).toBe(false)
    expect(open).not.toHaveBeenCalled()
    expect(openLink(click({ ctrlKey: true }), 'https://example.com', open)).toBe(true)
    expect(open).toHaveBeenCalledWith('https://example.com')
  })

  it('never opens another scheme, even with Ctrl', () => {
    const open = vi.fn()
    expect(openLink(click({ ctrlKey: true }), 'javascript:alert(1)', open)).toBe(false)
    expect(openLink(click({ ctrlKey: true }), 'file:///etc/passwd', open)).toBe(false)
    expect(open).not.toHaveBeenCalled()
  })
})

describe('openExternal', () => {
  afterEach(() => {
    delete window.__jumpoShell
    vi.restoreAllMocks()
  })

  it('goes through the shell when it can open the address', () => {
    const openURL = vi.fn()
    window.__jumpoShell = { openURL }
    const spy = vi.spyOn(window, 'open').mockImplementation(() => null)
    openExternal('https://example.com')
    expect(openURL).toHaveBeenCalledWith('https://example.com')
    expect(spy).not.toHaveBeenCalled()
  })

  it('falls back to a new window when the shell cannot', () => {
    window.__jumpoShell = { openURL: () => { throw new Error('no shell') } }
    const spy = vi.spyOn(window, 'open').mockImplementation(() => null)
    openExternal('https://example.com')
    expect(spy).toHaveBeenCalledWith('https://example.com', '_blank', 'noopener,noreferrer')
  })
})
