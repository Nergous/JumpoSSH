import { describe, expect, it } from 'vitest'
import {
  baseName,
  breadcrumbs,
  filterHidden,
  formatDate,
  formatSize,
  joinLocal,
  joinPath,
  localSeparator,
  nameProblem,
  normalizePath,
  parentDir,
  progressFraction,
  resolveInput,
  sortEntries,
  uniqueName,
  windowRange,
} from './sftpUtils'
import type { SftpEntry } from '../types'

const entry = (name: string, extra: Partial<SftpEntry> = {}): SftpEntry => ({
  name,
  path: '/' + name,
  size: 0,
  mode: '-rw-r--r--',
  isDir: false,
  isLink: false,
  modTime: 0,
  ...extra,
})

describe('paths', () => {
  it('joins with a single slash', () => {
    expect(joinPath('/', 'a')).toBe('/a')
    expect(joinPath('/home/u', 'a')).toBe('/home/u/a')
    expect(joinPath('/home/u/', 'a')).toBe('/home/u/a')
    expect(joinPath('', 'a')).toBe('a')
  })

  it('finds the parent', () => {
    expect(parentDir('/home/u/x')).toBe('/home/u')
    expect(parentDir('/home')).toBe('/')
    expect(parentDir('/')).toBe('/')
    expect(parentDir('/home/u/')).toBe('/home')
  })

  it('normalizes', () => {
    expect(normalizePath('/a//b/./c/../d/')).toBe('/a/b/d')
    expect(normalizePath('/..')).toBe('/')
    expect(normalizePath('  ')).toBe('')
  })

  it('resolves what is typed in the path bar', () => {
    expect(resolveInput('', '/x', '/home/u')).toBe('/x')
    expect(resolveInput('~', '/x', '/home/u')).toBe('/home/u')
    expect(resolveInput('~/docs', '/x', '/home/u')).toBe('/home/u/docs')
    expect(resolveInput('/etc/', '/x', '/home/u')).toBe('/etc')
    expect(resolveInput('sub/../y', '/x', '/home/u')).toBe('/x/y')
  })

  it('builds breadcrumbs', () => {
    expect(breadcrumbs('/')).toEqual([{ name: '/', path: '/' }])
    expect(breadcrumbs('/home/u')).toEqual([
      { name: '/', path: '/' },
      { name: 'home', path: '/home' },
      { name: 'u', path: '/home/u' },
    ])
    expect(breadcrumbs('')).toEqual([])
  })

  it('takes base names of remote and local paths', () => {
    expect(baseName('/a/b/c.txt')).toBe('c.txt')
    expect(baseName('C:\\Users\\me\\file.zip')).toBe('file.zip')
    expect(baseName('/a/b/')).toBe('b')
    expect(baseName('C:\\dir\\')).toBe('dir')
    expect(baseName('plain')).toBe('plain')
  })

  it('detects the local separator', () => {
    expect(localSeparator('C:\\Users\\me')).toBe('\\')
    expect(localSeparator('/home/me')).toBe('/')
    expect(joinLocal('C:\\Users\\me', 'a.txt')).toBe('C:\\Users\\me\\a.txt')
    expect(joinLocal('C:\\', 'a.txt')).toBe('C:\\a.txt')
    expect(joinLocal('/home/me', 'a.txt')).toBe('/home/me/a.txt')
  })
})

describe('formatting', () => {
  it('formats sizes', () => {
    expect(formatSize(0)).toBe('0 B')
    expect(formatSize(1023)).toBe('1023 B')
    expect(formatSize(1024)).toBe('1 KB')
    expect(formatSize(1536)).toBe('1.5 KB')
    expect(formatSize(5 * 1024 * 1024)).toBe('5 MB')
    expect(formatSize(150 * 1024 * 1024)).toBe('150 MB')
    expect(formatSize(3 * 1024 ** 3)).toBe('3 GB')
    expect(formatSize(-1)).toBe('')
  })

  it('formats dates in local time', () => {
    const d = new Date(2025, 2, 7, 4, 5)
    expect(formatDate(d.getTime())).toBe('2025-03-07 04:05')
    expect(formatDate(0)).toBe('')
  })

  it('computes progress', () => {
    expect(progressFraction(5, 10)).toBe(0.5)
    expect(progressFraction(5, 0)).toBeNull()
    expect(progressFraction(20, 10)).toBe(1)
  })
})

describe('sortEntries', () => {
  const list = [
    entry('b.txt', { size: 5, modTime: 300 }),
    entry('zdir', { isDir: true, modTime: 100 }),
    entry('a.txt', { size: 50, modTime: 100 }),
    entry('adir', { isDir: true, modTime: 200 }),
    entry('file10', { size: 1, modTime: 400 }),
    entry('file2', { size: 2, modTime: 400 }),
  ]
  const names = (key: 'name' | 'size' | 'date', dir: 'asc' | 'desc') => sortEntries(list, key, dir).map((e) => e.name)

  it('keeps directories first by name, numerically', () => {
    expect(names('name', 'asc')).toEqual(['adir', 'zdir', 'a.txt', 'b.txt', 'file2', 'file10'])
  })

  it('keeps directories first when descending', () => {
    expect(names('name', 'desc')).toEqual(['zdir', 'adir', 'file10', 'file2', 'b.txt', 'a.txt'])
  })

  it('sorts by size with name as a tie-breaker', () => {
    expect(names('size', 'asc')).toEqual(['adir', 'zdir', 'file10', 'file2', 'b.txt', 'a.txt'])
    expect(names('size', 'desc')).toEqual(['adir', 'zdir', 'a.txt', 'b.txt', 'file2', 'file10'])
  })

  it('sorts by date', () => {
    expect(names('date', 'asc')).toEqual(['zdir', 'adir', 'a.txt', 'b.txt', 'file2', 'file10'])
    expect(names('date', 'desc')).toEqual(['adir', 'zdir', 'file2', 'file10', 'b.txt', 'a.txt'])
  })

  it('does not mutate the input', () => {
    const copy = [...list]
    sortEntries(list, 'size', 'desc')
    expect(list).toEqual(copy)
  })
})

describe('filterHidden', () => {
  const list = [entry('.bashrc'), entry('a'), entry('.ssh', { isDir: true })]
  it('hides dot files on request', () => {
    expect(filterHidden(list, false).map((e) => e.name)).toEqual(['a'])
    expect(filterHidden(list, true)).toHaveLength(3)
  })
})

describe('names', () => {
  it('validates', () => {
    expect(nameProblem('')).toBe('empty')
    expect(nameProblem('   ')).toBe('empty')
    expect(nameProblem('..')).toBe('invalid')
    expect(nameProblem('a/b')).toBe('invalid')
    expect(nameProblem('ok name.txt')).toBe('')
  })

  it('suggests unique names', () => {
    expect(uniqueName('New folder', [])).toBe('New folder')
    expect(uniqueName('New folder', ['New folder'])).toBe('New folder 2')
    expect(uniqueName('New folder', ['New folder', 'New folder 2'])).toBe('New folder 3')
    expect(uniqueName('a.txt', ['a.txt'])).toBe('a 2.txt')
    expect(uniqueName('.env', ['.env'])).toBe('.env 2')
  })
})

describe('windowRange', () => {
  it('renders everything of a short list', () => {
    expect(windowRange(3, 0, 600, 28)).toEqual({ start: 0, end: 3, before: 0, after: 0 })
    expect(windowRange(0, 0, 600, 28)).toEqual({ start: 0, end: 0, before: 0, after: 0 })
  })

  it('renders only the viewport and a margin of a long list, with spacers for the rest', () => {
    const w = windowRange(10000, 28 * 500, 280, 28, 5)
    expect(w.start).toBe(495)
    expect(w.end).toBe(500 + 11 + 5)
    expect(w.before).toBe(495 * 28)
    expect(w.after).toBe((10000 - w.end) * 28)
    expect(w.before + (w.end - w.start) * 28 + w.after).toBe(10000 * 28) // the scroll height stays right
  })

  it('stays inside the list near both ends and when scrolled past the end', () => {
    expect(windowRange(100, 0, 280, 28, 5).start).toBe(0)
    const end = windowRange(100, 28 * 1000, 280, 28, 5)
    expect(end.end).toBe(100)
    expect(end.end).toBeGreaterThan(end.start)
  })
})