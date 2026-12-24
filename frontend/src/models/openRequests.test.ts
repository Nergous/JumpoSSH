import { describe, expect, it } from 'vitest'
import { createOpenRequests } from './openRequests'
import type { ServerView } from '../types'

const server = (id: string): ServerView => ({
  id, name: id, host: 'h', user: 'u', port: 22, hasPassword: false, group: '', tags: [], favorite: false, routeName: '', color: '', production: false,
})

function setup(known: string[], loaded: boolean) {
  const state = { loaded, known }
  const opened: string[] = []
  const requests = createOpenRequests({
    isLoaded: () => state.loaded,
    find: (id) => (state.known.includes(id) ? server(id) : undefined),
    open: (s) => opened.push(s.id),
  })
  return { state, opened, requests }
}

describe('createOpenRequests', () => {
  it('opens a known server at once when the list is loaded', () => {
    const { opened, requests } = setup(['a', 'b'], true)
    requests.request('b')
    expect(opened).toEqual(['b'])
    expect(requests.pending()).toBe(0)
  })

  it('ignores an unknown id', () => {
    const { opened, requests } = setup(['a'], true)
    requests.request('zzz')
    expect(opened).toEqual([])
    expect(requests.pending()).toBe(0)
  })

  it('keeps requests until the list is loaded, then opens each once', () => {
    const { state, opened, requests } = setup([], false)
    requests.request('a')
    requests.request('ghost')
    requests.request('b')
    expect(opened).toEqual([])
    expect(requests.pending()).toBe(3)
    expect(requests.flush()).toBe(0) // still not loaded

    state.known = ['a', 'b']
    state.loaded = true
    expect(requests.flush()).toBe(2)
    expect(opened).toEqual(['a', 'b'])
    expect(requests.pending()).toBe(0)
    expect(requests.flush()).toBe(0) // nothing is opened twice
    expect(opened).toEqual(['a', 'b'])
  })

  it('ignores a malformed payload', () => {
    const { opened, requests } = setup(['a'], true)
    requests.request(undefined)
    requests.request('')
    requests.request(42)
    expect(opened).toEqual([])
    expect(requests.pending()).toBe(0)
  })

  it('works again later while the program keeps running', () => {
    const { opened, requests } = setup(['a'], true)
    requests.request('a')
    requests.request('a')
    expect(opened).toEqual(['a', 'a']) // each request opens its own tab
  })
})
