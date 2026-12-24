import { describe, expect, it } from 'vitest'
import { cdCommand, nextDir, parseDirReport } from './terminalDir'

describe('parseDirReport', () => {
  it.each([
    ['file://web-01/var/log', 'web-01', '/var/log'],
    ['file:///srv', '', '/srv'],
    ['FILE://Web-01.Example.com/srv', 'web-01.example.com', '/srv'],
    ['file://web/', 'web', '/'],
    ['file://web/var/log/', 'web', '/var/log'],
    ['file://web/a%20b/%D0%B6', 'web', '/a b/ж'],
    ['file://web/a b/ж', 'web', '/a b/ж'], // shells that escape nothing
    ['file://web/50%25', 'web', '/50%'],
    ['file://web/c#/what?', 'web', '/c#/what?'], // part of the name, not of a URL
  ])('%s', (data, host, path) => {
    expect(parseDirReport(data)).toEqual({ host, path })
  })

  it.each([
    ['nothing', ''],
    ['a bare path', '/var/log'],
    ['another scheme', 'http://web/var'],
    ['no path', 'file://web'],
    ['broken escapes', 'file://web/%zz'],
    ['bytes that are not UTF-8', 'file://web/%ff'],
    ['an escaped line break', 'file://web/a%0Arm%20-rf'],
    ['an escaped escape', 'file://web/a%1b]0;x'],
    ['a C1 control character', 'file://web/a%C2%9bx'],
    ['a strange host', 'file://we b/var'],
    ['a user in the host', 'file://root@web/var'],
    ['an endless path', `file://web/${'a'.repeat(20000)}`],
  ])('refuses %s', (_name, data) => {
    expect(parseDirReport(data)).toBeNull()
  })
})

describe('nextDir', () => {
  it('the first report names the server; folders of another machine count as unknown', () => {
    let known = nextDir({ cwd: null, cwdHost: null }, { host: 'web', path: '/srv' })
    expect(known).toEqual({ cwd: '/srv', cwdHost: 'web' })
    known = nextDir(known, { host: 'db', path: '/root' }) // `ssh db` typed in the terminal
    expect(known).toEqual({ cwd: null, cwdHost: 'web' })
    known = nextDir(known, { host: 'web', path: '/srv/app' }) // and back
    expect(known).toEqual({ cwd: '/srv/app', cwdHost: 'web' })
  })

  it('works with reports that name no host', () => {
    expect(nextDir({ cwd: '/a', cwdHost: '' }, { host: '', path: '/b' })).toEqual({ cwd: '/b', cwdHost: '' })
  })
})

describe('cdCommand', () => {
  it.each([
    ['/var/log', "cd '/var/log'"],
    ['/a b/$(reboot)/`x`;rm', "cd '/a b/$(reboot)/`x`;rm'"],
    ["/it's", "cd '/it'\\''s'"],
    ["/'; reboot; '", "cd '/'\\''; reboot; '\\'''"],
  ])('quotes %s', (path, command) => {
    expect(cdCommand(path)).toBe(command)
  })

  it('refuses what would press a key or is not an absolute path', () => {
    for (const p of ['/a\nreboot\n', '/a\r', '/a\x03', '/a\x1b[A', '/a\x9b', 'relative', '-', '']) expect(cdCommand(p), JSON.stringify(p)).toBeNull()
  })
})