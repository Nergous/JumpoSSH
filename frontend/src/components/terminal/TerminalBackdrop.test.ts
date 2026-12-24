import { afterEach, describe, expect, it, vi } from 'vitest'
import { createApp, nextTick, ref } from 'vue'

const look = vi.hoisted(() => ({ value: null as unknown as { current: { value: unknown }; picture: { value: string }; seeThrough: { value: boolean } } }))
vi.mock('../../composables/useAppearance', () => ({ useAppearance: () => look.value }))

import view from '../tabs/TabView.vue?raw'
import TerminalBackdrop from './TerminalBackdrop.vue'

afterEach(() => (document.body.innerHTML = ''))

describe('TerminalBackdrop', () => {
  it('the slider of the window sets the cover, unless a picture lies over the effect', async () => {
    const picture = ref('')
    look.value = { current: ref({ cover: 84, blur: 0, glass: 40 }), picture, seeThrough: ref(true) }
    const host = document.createElement('div')
    const app = createApp(TerminalBackdrop)
    app.mount(host)
    const cover = () => host.querySelector<HTMLElement>('.cover')!.style.opacity
    expect(cover()).toBe('0.6')
    picture.value = 'blob:x'
    await nextTick()
    expect(cover()).toBe('0.84')
    app.unmount()
  })

  it('nothing between it and the terminals paints a colour of its own', () => {
    for (const name of ['tabview', 'main', 'panes', 'pane', 'body']) {
      const rules = [...view.matchAll(new RegExp(`^\\.${name} \\{([^}]*)\\}`, 'gm'))]
      expect(rules.length, name).toBeGreaterThan(0)
      for (const [, css] of rules) expect((css!.match(/background: [^;]+/g) ?? []).filter((x) => x !== 'background: var(--term-fill)'), name).toEqual([])
    }
  })
})