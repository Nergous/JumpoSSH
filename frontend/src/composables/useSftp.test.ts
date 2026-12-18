import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { SftpEntry, TransferEvent } from '../types'

const mocks = vi.hoisted(() => {
  const handlers: Array<(ev: TransferEvent) => void> = []
  const unsubscribe = vi.fn()
  return {
    handlers,
    unsubscribe,
    api: {
      sftpOpen: vi.fn(),
      sftpList: vi.fn(),
      sftpMkdir: vi.fn(),
      sftpRename: vi.fn(),
      sftpRemove: vi.fn(),
      sftpExists: vi.fn(),
      sftpPickDownload: vi.fn(),
      sftpPickUpload: vi.fn(),
      sftpDownload: vi.fn(),
      sftpUpload: vi.fn(),
      sftpCancel: vi.fn(),
      sftpEdit: vi.fn(),
    },
    onEvent: vi.fn((_name: string, handler: (ev: TransferEvent) => void) => {
      handlers.push(handler)
      return unsubscribe
    }),
  }
})

vi.mock('../api', () => ({
  api: mocks.api,
  onEvent: mocks.onEvent,
  errorText: (e: unknown) => String(e instanceof Error ? e.message : e).replace(/^Error:\s*/, ''),
}))

import { createSftp, DISMISS_ERROR_MS, DISMISS_MS } from './useSftp'
import { setSessionResolver, useTransfers } from './useTransfers'

const api = mocks.api
const store = useTransfers()
let stopStore: () => void = () => {}

function file(dir: string, name: string, extra: Partial<SftpEntry> = {}): SftpEntry {
  return { name, path: `${dir === '/' ? '' : dir}/${name}`, size: 10, mode: '-rw-r--r--', isDir: false, isLink: false, modTime: 1000, ...extra }
}
const folder = (dir: string, name: string) => file(dir, name, { isDir: true, size: 0 })

const FS: Record<string, SftpEntry[]> = {
  '/home/u': [folder('/home/u', 'docs'), file('/home/u', 'a.txt'), file('/home/u', 'b.txt', { size: 99 }), file('/home/u', '.rc')],
  '/home/u/docs': [file('/home/u/docs', 'x.md')],
  '/home': [folder('/home', 'u')],
  '/': [folder('/', 'home')],
}

function event(extra: Partial<TransferEvent> = {}): TransferEvent {
  return { id: 't1', session: 's1', state: 'running', name: 'a.txt', done: 1, total: 10, index: 1, count: 1, message: '', ...extra }
}

async function opened() {
  const s = createSftp('s1')
  await s.open()
  return s
}

beforeEach(() => {
  mocks.handlers.length = 0
  for (const fn of Object.values(api)) fn.mockReset()
  mocks.unsubscribe.mockReset()
  store.reset()
  setSessionResolver(() => null)
  stopStore = store.listen() // the global transfer store feeds every panel
  api.sftpOpen.mockResolvedValue({ home: '/home/u' })
  api.sftpList.mockImplementation(async (_sid: string, dir: string) => {
    if (!(dir in FS)) throw new Error(`open ${dir}: no such file`)
    return FS[dir]
  })
  api.sftpMkdir.mockResolvedValue(undefined)
  api.sftpRename.mockResolvedValue(undefined)
  api.sftpRemove.mockResolvedValue(undefined)
  api.sftpExists.mockResolvedValue([])
  api.sftpDownload.mockResolvedValue('t1')
  api.sftpUpload.mockResolvedValue('t1')
  api.sftpCancel.mockResolvedValue(undefined)
})

afterEach(() => {
  stopStore()
  vi.useRealTimers()
})

describe('opening and navigation', () => {
  it('lists the home directory with directories first', async () => {
    const s = await opened()
    expect(api.sftpOpen).toHaveBeenCalledWith('s1')
    expect(api.sftpList).toHaveBeenCalledWith('s1', '/home/u')
    expect(s.path.value).toBe('/home/u')
    expect(s.visible.value.map((e) => e.name)).toEqual(['docs', '.rc', 'a.txt', 'b.txt'])
    expect(s.loading.value).toBe(false)
    expect(s.error.value).toBe('')
  })

  it('hides dot files on request', async () => {
    const s = await opened()
    s.showHidden.value = false
    expect(s.visible.value.map((e) => e.name)).toEqual(['docs', 'a.txt', 'b.txt'])
  })

  it('enters a directory, goes up, back and forward', async () => {
    const s = await opened()
    await s.openEntry(s.visible.value[0]!)
    expect(s.path.value).toBe('/home/u/docs')
    expect(s.canBack.value).toBe(true)
    await s.goUp()
    expect(s.path.value).toBe('/home/u')
    expect(s.selectedEntries.value.map((e) => e.name)).toEqual(['docs']) // the folder we came from
    await s.goBack()
    expect(s.path.value).toBe('/home/u/docs')
    expect(s.canForward.value).toBe(true)
    await s.goForward()
    expect(s.path.value).toBe('/home/u')
    await s.goBack()
    await s.goBack()
    expect(s.canBack.value).toBe(false)
  })

  it('does not open files and stops going up at the root', async () => {
    const s = await opened()
    await s.openEntry(s.visible.value.find((e) => e.name === 'a.txt')!)
    expect(s.path.value).toBe('/home/u')
    await s.navigate('/')
    expect(s.canUp.value).toBe(false)
    api.sftpList.mockClear()
    await s.goUp()
    expect(api.sftpList).not.toHaveBeenCalled()
  })

  it('navigates from the path bar: relative, home and absolute', async () => {
    const s = await opened()
    await s.navigate('docs')
    expect(s.path.value).toBe('/home/u/docs')
    await s.navigate('~')
    expect(s.path.value).toBe('/home/u')
    await s.navigate('/home/')
    expect(s.path.value).toBe('/home')
    await s.goHome()
    expect(s.path.value).toBe('/home/u')
  })

  it('keeps the old listing and shows the error when a directory cannot be read', async () => {
    const s = await opened()
    expect(await s.navigate('/nope')).toBe(false)
    expect(s.path.value).toBe('/home/u')
    expect(s.visible.value).toHaveLength(4)
    expect(s.error.value).toContain('no such file')
    expect(s.loading.value).toBe(false)
  })

  it('retries the failed action and clears the error', async () => {
    const s = await opened()
    await s.navigate('/late-not-yet')
    expect(s.error.value).not.toBe('')
    FS['/late-not-yet'] = [file('/late-not-yet', 'ok')]
    await s.retry()
    expect(s.error.value).toBe('')
    expect(s.path.value).toBe('/late-not-yet')
    delete FS['/late-not-yet']
  })

  it('reports a failed open and retries opening', async () => {
    api.sftpOpen.mockRejectedValueOnce(new Error('session lost'))
    const s = createSftp('s1')
    await s.open()
    expect(s.error.value).toBe('session lost')
    expect(s.ready.value).toBe(false)
    expect(s.loading.value).toBe(false)
    await s.retry()
    expect(s.ready.value).toBe(true)
    expect(s.path.value).toBe('/home/u')
    expect(s.error.value).toBe('')
  })

  it('stays usable after the session is lost during a refresh', async () => {
    const s = await opened()
    api.sftpList.mockRejectedValueOnce(new Error('session closed'))
    await s.refresh()
    expect(s.error.value).toBe('session closed')
    expect(s.visible.value).toHaveLength(4)
    await s.retry()
    expect(s.error.value).toBe('')
  })

  it('treats a null listing as empty', async () => {
    api.sftpList.mockResolvedValueOnce(null)
    const s = await opened()
    expect(s.visible.value).toEqual([])
  })

  it('ignores a stale listing that arrives late', async () => {
    const s = await opened()
    let release: (v: SftpEntry[]) => void = () => {}
    api.sftpList.mockImplementationOnce(() => new Promise<SftpEntry[]>((r) => (release = r)))
    const slow = s.navigate('/home')
    await s.navigate('/')
    release(FS['/home']!)
    await slow
    expect(s.path.value).toBe('/')
  })
})

describe('sorting and selection', () => {
  it('sorts by clicked header, directories stay first', async () => {
    const s = await opened()
    s.setSort('size')
    s.setSort('size')
    expect(s.sortDir.value).toBe('desc')
    expect(s.visible.value.map((e) => e.name)).toEqual(['docs', 'b.txt', '.rc', 'a.txt'])
  })

  it('selects with click, ctrl and shift', async () => {
    const s = await opened()
    const [docs, rc, a, b] = s.visible.value as [SftpEntry, SftpEntry, SftpEntry, SftpEntry]
    s.select(docs)
    s.select(a, { ctrl: true })
    expect([...s.selected.value].sort()).toEqual([docs.path, a.path].sort())
    s.select(a, { ctrl: true })
    expect([...s.selected.value]).toEqual([docs.path])
    s.select(rc)
    s.select(b, { shift: true })
    expect(s.selectedEntries.value.map((e) => e.name)).toEqual(['.rc', 'a.txt', 'b.txt'])
    s.select(a)
    expect(s.selectedEntries.value.map((e) => e.name)).toEqual(['a.txt'])
  })

  it('moves with the keyboard', async () => {
    const s = await opened()
    s.moveCursor(1)
    expect(s.cursor.value).toBe('/home/u/docs')
    s.moveCursor(1)
    s.moveCursor(1, true)
    expect(s.selectedEntries.value.map((e) => e.name)).toEqual(['.rc', 'a.txt'])
    s.moveTo(999)
    expect(s.cursor.value).toBe('/home/u/b.txt')
    s.moveCursor(-100)
    expect(s.cursor.value).toBe('/home/u/docs')
    s.selectAll()
    expect(s.selected.value.size).toBe(4)
  })

  it('drops selection of entries that vanished on refresh', async () => {
    const s = await opened()
    s.selectAll()
    api.sftpList.mockResolvedValueOnce([file('/home/u', 'a.txt')])
    await s.refresh()
    expect([...s.selected.value]).toEqual(['/home/u/a.txt'])
  })
})

describe('rename, mkdir, delete', () => {
  it('renames after validating the name', async () => {
    const s = await opened()
    const a = s.visible.value.find((e) => e.name === 'a.txt')!
    s.select(a)
    s.startRename()
    expect(s.renaming.value).toEqual({ path: a.path, text: 'a.txt' })
    s.renaming.value!.text = 'b.txt'
    await s.commitRename()
    expect(s.editError.value).toContain('sftp.errors.nameExists')
    expect(api.sftpRename).not.toHaveBeenCalled()
    s.renaming.value!.text = 'bad/name'
    await s.commitRename()
    expect(s.editError.value).toBe('sftp.errors.nameInvalid')
    s.renaming.value!.text = 'c.txt'
    FS['/home/u'] = [folder('/home/u', 'docs'), file('/home/u', 'c.txt'), file('/home/u', 'b.txt')]
    await s.commitRename()
    expect(api.sftpRename).toHaveBeenCalledWith('s1', '/home/u/a.txt', '/home/u/c.txt')
    expect(s.renaming.value).toBeNull()
    expect(s.selectedEntries.value.map((e) => e.name)).toEqual(['c.txt'])
    FS['/home/u'] = [folder('/home/u', 'docs'), file('/home/u', 'a.txt'), file('/home/u', 'b.txt', { size: 99 }), file('/home/u', '.rc')]
  })

  it('cancels an unchanged rename without calling the backend', async () => {
    const s = await opened()
    s.startRename(s.visible.value[1]!)
    await s.commitRename()
    expect(api.sftpRename).not.toHaveBeenCalled()
    expect(s.renaming.value).toBeNull()
  })

  it('shows a rename failure with retry', async () => {
    const s = await opened()
    s.startRename(s.visible.value[2]!)
    s.renaming.value!.text = 'zzz'
    api.sftpRename.mockRejectedValueOnce(new Error('permission denied'))
    await s.commitRename()
    expect(s.error.value).toBe('permission denied')
    await s.retry()
    expect(api.sftpRename).toHaveBeenCalledTimes(2)
    expect(s.error.value).toBe('')
  })

  it('proposes a unique name for a new folder and creates it', async () => {
    const s = await opened()
    s.startMkdir()
    expect(s.creating.value!.text).toBe('sftp.newFolderName')
    s.creating.value!.text = '  fresh '
    await s.commitMkdir()
    expect(api.sftpMkdir).toHaveBeenCalledWith('s1', '/home/u/fresh')
    expect(s.creating.value).toBeNull()
  })

  it('refuses an existing folder name', async () => {
    const s = await opened()
    s.startMkdir()
    s.creating.value!.text = 'docs'
    await s.commitMkdir()
    expect(api.sftpMkdir).not.toHaveBeenCalled()
    expect(s.creating.value).not.toBeNull()
    expect(s.editError.value).toContain('nameExists')
    s.cancelEdit()
    expect(s.creating.value).toBeNull()
  })

  it('asks before deleting and deletes the selection', async () => {
    const s = await opened()
    s.select(s.visible.value[1]!)
    s.select(s.visible.value[2]!, { ctrl: true })
    s.requestRemove()
    expect(s.pending.value?.kind).toBe('delete')
    expect(api.sftpRemove).not.toHaveBeenCalled()
    await s.confirmPending()
    expect(api.sftpRemove.mock.calls.map((c) => c[1])).toEqual(['/home/u/.rc', '/home/u/a.txt'])
    expect(s.pending.value).toBeNull()
  })

  it('does not delete when cancelled', async () => {
    const s = await opened()
    s.requestRemove([s.visible.value[0]!])
    s.cancelPending()
    expect(s.pending.value).toBeNull()
    expect(api.sftpRemove).not.toHaveBeenCalled()
  })

  it('reports a delete failure and retries the rest', async () => {
    const s = await opened()
    const [docs, , a] = s.visible.value as [SftpEntry, SftpEntry, SftpEntry]
    s.requestRemove([docs, a])
    api.sftpRemove.mockRejectedValueOnce(new Error('permission denied'))
    await s.confirmPending()
    expect(s.error.value).toBe('permission denied')
    api.sftpRemove.mockClear()
    await s.retry()
    expect(api.sftpRemove.mock.calls.map((c) => c[1])).toEqual([docs.path, a.path])
  })
})

describe('downloads and uploads', () => {
  it('downloads one item to the picked path', async () => {
    const s = await opened()
    api.sftpPickDownload.mockResolvedValue('C:\\dl\\a.txt')
    await s.download([s.visible.value[2]!])
    expect(api.sftpPickDownload).toHaveBeenCalledWith('a.txt', false)
    expect(api.sftpDownload).toHaveBeenCalledWith('s1', '/home/u/a.txt', 'C:\\dl\\a.txt')
  })

  it('does nothing when the dialog is cancelled', async () => {
    const s = await opened()
    api.sftpPickDownload.mockResolvedValue('')
    await s.download([s.visible.value[2]!])
    expect(api.sftpDownload).not.toHaveBeenCalled()
  })

  it('downloads several items into one picked folder with the local separator', async () => {
    const s = await opened()
    api.sftpPickDownload.mockResolvedValue('C:\\dl')
    await s.download([s.visible.value[0]!, s.visible.value[2]!])
    expect(api.sftpPickDownload).toHaveBeenCalledTimes(1)
    expect(api.sftpPickDownload).toHaveBeenCalledWith('', true)
    expect(api.sftpDownload.mock.calls.map((c) => c[2])).toEqual(['C:\\dl\\docs', 'C:\\dl\\a.txt'])

    api.sftpDownload.mockClear()
    api.sftpPickDownload.mockResolvedValue('/tmp/dl')
    await s.download([s.visible.value[2]!, s.visible.value[3]!])
    expect(api.sftpDownload.mock.calls.map((c) => c[2])).toEqual(['/tmp/dl/a.txt', '/tmp/dl/b.txt'])
  })

  it('shows a download error', async () => {
    const s = await opened()
    api.sftpPickDownload.mockResolvedValue('/tmp/a.txt')
    api.sftpDownload.mockRejectedValueOnce(new Error('disk full'))
    await s.download([s.visible.value[2]!])
    expect(s.error.value).toBe('disk full')
  })

  it('uploads straight away when nothing exists', async () => {
    const s = await opened()
    await s.upload(['C:\\x\\new.txt', '/tmp/dir'])
    expect(api.sftpExists).toHaveBeenCalledWith('s1', ['/home/u/new.txt', '/home/u/dir'])
    expect(api.sftpUpload).toHaveBeenCalledWith('s1', '/home/u', ['C:\\x\\new.txt', '/tmp/dir'])
    expect(s.pending.value).toBeNull()
  })

  it('asks before overwriting and uploads on confirmation', async () => {
    const s = await opened()
    api.sftpExists.mockResolvedValue(['/home/u/a.txt'])
    await s.upload(['/tmp/a.txt', '/tmp/b2.txt'])
    expect(api.sftpUpload).not.toHaveBeenCalled()
    expect(s.pending.value).toEqual({ kind: 'overwrite', dir: '/home/u', paths: ['/tmp/a.txt', '/tmp/b2.txt'], existing: ['a.txt'] })
    await s.confirmPending()
    expect(api.sftpUpload).toHaveBeenCalledWith('s1', '/home/u', ['/tmp/a.txt', '/tmp/b2.txt'])
  })

  it('drops the upload when the overwrite is declined', async () => {
    const s = await opened()
    api.sftpExists.mockResolvedValue(['/home/u/a.txt'])
    await s.upload(['/tmp/a.txt'])
    s.cancelPending()
    expect(api.sftpUpload).not.toHaveBeenCalled()
  })

  it('uploads what the picker returned and ignores cancel', async () => {
    const s = await opened()
    api.sftpPickUpload.mockResolvedValueOnce([])
    await s.pickUpload(false)
    expect(api.sftpUpload).not.toHaveBeenCalled()
    api.sftpPickUpload.mockResolvedValueOnce(['/tmp/folder'])
    await s.pickUpload(true)
    expect(api.sftpPickUpload).toHaveBeenLastCalledWith(true)
    expect(api.sftpUpload).toHaveBeenCalledWith('s1', '/home/u', ['/tmp/folder'])
  })

  it('shows an upload error with retry', async () => {
    const s = await opened()
    api.sftpUpload.mockRejectedValueOnce(new Error('permission denied'))
    await s.upload(['/tmp/a'])
    expect(s.error.value).toBe('permission denied')
    await s.retry()
    expect(api.sftpUpload).toHaveBeenCalledTimes(2)
  })
})

describe('transfer events', () => {
  it('reads the progress from the global store, which listens to the Go events', async () => {
    await opened()
    expect(mocks.onEvent).toHaveBeenCalledWith('sftp:progress', expect.any(Function))
  })

  it('does not show transfers that finished before the panel was opened', async () => {
    mocks.handlers[0]!(event({ id: 'old', state: 'done' }))
    mocks.handlers[0]!(event({ id: 'live' }))
    const s = await opened()
    expect(s.transfers.value.map((x) => x.id)).toEqual(['live'])
  })

  it('records the whole path list of an upload so a retry resumes where it stopped', async () => {
    const s = await opened()
    api.sftpUpload.mockResolvedValue('up1')
    await s.upload(['/tmp/a', '/tmp/b', '/tmp/c'])
    mocks.handlers[0]!(event({ id: 'up1', kind: 'upload', remote: '/home/u', local: '/tmp/b', index: 2, count: 3, state: 'error', message: 'x' }))
    api.sftpUpload.mockClear()
    setSessionResolver(() => ({ tabKey: 't', title: 'prod', alive: true }))
    await s.retryTransfer('up1')
    expect(api.sftpUpload).toHaveBeenCalledWith('s1', '/home/u', ['/tmp/b', '/tmp/c']) // /tmp/a was done
  })

  it('shows only the events of its own session and updates by id', async () => {
    const s = await opened()
    const emit = mocks.handlers[0]!
    emit(event())
    emit(event({ id: 'other', session: 's2' }))
    emit(event({ done: 5 }))
    expect(s.transfers.value).toHaveLength(1)
    expect(s.transfers.value[0]!.done).toBe(5)
    emit(event({ id: 't2', name: 'b' }))
    expect(s.transfers.value.map((x) => x.id)).toEqual(['t1', 't2'])
  })

  it('dismisses finished transfers after a delay and refreshes the listing', async () => {
    const s = await opened()
    vi.useFakeTimers()
    api.sftpList.mockClear()
    const emit = mocks.handlers[0]!
    emit(event({ state: 'done', done: 10 }))
    emit(event({ id: 'run', state: 'running' }))
    expect(s.transfers.value).toHaveLength(2)
    await vi.advanceTimersByTimeAsync(300)
    expect(api.sftpList).toHaveBeenCalledTimes(1)
    await vi.advanceTimersByTimeAsync(DISMISS_MS)
    expect(s.transfers.value.map((x) => x.id)).toEqual(['run'])
    s.dispose()
  })

  it('keeps failures longer and ignores late running updates of a finished transfer', async () => {
    const s = await opened()
    vi.useFakeTimers()
    const emit = mocks.handlers[0]!
    emit(event({ state: 'error', message: 'boom' }))
    emit(event({ state: 'running' }))
    expect(s.transfers.value[0]!.state).toBe('error')
    await vi.advanceTimersByTimeAsync(DISMISS_MS + 100)
    expect(s.transfers.value).toHaveLength(1)
    await vi.advanceTimersByTimeAsync(DISMISS_ERROR_MS)
    expect(s.transfers.value).toHaveLength(0)
    s.dispose()
  })

  it('cancels and dismisses by id', async () => {
    const s = await opened()
    mocks.handlers[0]!(event())
    await s.cancelTransfer('t1')
    expect(api.sftpCancel).toHaveBeenCalledWith('t1')
    s.dismissTransfer('t1')
    expect(s.transfers.value).toEqual([])
  })

  it('ignores events after dispose', async () => {
    const s = await opened()
    s.dispose()
    mocks.handlers[0]!(event())
    expect(s.transfers.value).toEqual([])
  })
})

describe('external editor', () => {
  it('opens a single file by its full path', async () => {
    api.sftpEdit.mockResolvedValue('e1')
    const s = await opened()
    expect(await s.editExternally(s.visible.value.find((e) => e.name === 'a.txt'))).toBe(true)
    expect(api.sftpEdit).toHaveBeenCalledWith('s1', '/home/u/a.txt')
  })

  it('never opens a directory, and uses the selected file by default', async () => {
    api.sftpEdit.mockResolvedValue('e1')
    const s = await opened()
    expect(await s.editExternally(s.visible.value[0])).toBe(false) // docs
    expect(api.sftpEdit).not.toHaveBeenCalled()
    s.select(s.visible.value.find((e) => e.name === 'b.txt')!)
    expect(await s.editExternally()).toBe(true)
    expect(api.sftpEdit).toHaveBeenCalledWith('s1', '/home/u/b.txt')
  })

  it('reports a failure instead of throwing', async () => {
    api.sftpEdit.mockRejectedValue(new Error('no editor'))
    const s = await opened()
    expect(await s.editExternally(s.visible.value.find((e) => e.name === 'a.txt'))).toBe(false)
  })
})
