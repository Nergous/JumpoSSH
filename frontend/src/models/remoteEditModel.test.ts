import { describe, expect, it } from 'vitest'
import { en } from '../i18n/en'
import { ru } from '../i18n/ru'
import { editToast } from './remoteEditModel'
import type { SftpEditEvent } from '../types'

const ev = (state: SftpEditEvent['state'], message = ''): SftpEditEvent => ({
  id: 'e1', session: 's1', name: 'nginx.conf', remote: '/etc/nginx/nginx.conf', state, message,
})

/** A translator that shows the key and its parameters, so the tests do not depend on the wording. */
const t = (key: string, params: Record<string, unknown> = {}) => `${key}:${JSON.stringify(params)}`

describe('editToast', () => {
  it('announces that a file was opened and when a save was uploaded', () => {
    expect(editToast(ev('watching'), t)).toEqual({ kind: 'info', text: 'sftp.edit.watching:{"name":"nginx.conf"}' })
    expect(editToast(ev('uploaded'), t)).toEqual({ kind: 'info', text: 'sftp.edit.uploaded:{"name":"nginx.conf"}' })
  })

  it('stays quiet while uploading', () => {
    expect(editToast(ev('uploading'), t)).toBeNull()
  })

  it('reports a conflict and an error as error toasts with the message', () => {
    expect(editToast(ev('conflict', 'The file changed on the server.'), t)).toEqual({
      kind: 'error',
      text: 'sftp.edit.conflict:{"name":"nginx.conf","message":"The file changed on the server."}',
    })
    expect(editToast(ev('error', 'disk full'), t)).toEqual({ kind: 'error', text: 'sftp.edit.error:{"name":"nginx.conf","message":"disk full"}' })
  })

  it('shows the path of an unsent copy when the watch stops, and nothing for a plain stop', () => {
    expect(editToast(ev('stopped', 'C:\\Temp\\nginx.conf'), t)).toEqual({
      kind: 'info',
      text: 'sftp.edit.stopped:{"name":"nginx.conf","path":"C:\\\\Temp\\\\nginx.conf"}',
    })
    expect(editToast(ev('stopped'), t)).toBeNull()
    expect(editToast(ev('stopped', '   '), t)).toBeNull()
  })

  it('falls back to the remote path when the name is empty', () => {
    expect(editToast({ ...ev('uploaded'), name: '' }, t)!.text).toContain('/etc/nginx/nginx.conf')
  })

  it('has real texts for every state in both languages', () => {
    for (const messages of [en, ru]) {
      for (const key of ['watching', 'uploaded', 'conflict', 'error', 'stopped', 'failed'] as const) {
        expect(messages.sftp.edit[key].length).toBeGreaterThan(0)
      }
    }
  })
})
