import { afterEach, expect, it } from 'vitest'
import { createApp, defineComponent, h, ref, type App } from 'vue'
import { useFocusTrap } from './useFocusTrap'

let app: App | null = null
const host = document.body.appendChild(document.createElement('div'))

afterEach(() => {
  app?.unmount()
  app = null
})

it('Tab goes round inside the dialog, past the tabs that are not selected', () => {
  const Dialog = defineComponent({
    setup() {
      const root = ref<HTMLElement>()
      useFocusTrap(root)
      return () => h('div', { ref: root }, [
        h('button', { id: 'first' }),
        h('button', { id: 'selected', role: 'tab', tabindex: 0 }),
        h('button', { id: 'other', role: 'tab', tabindex: -1 }),
      ])
    },
  })
  app = createApp(Dialog)
  app.mount(host)
  const press = (shiftKey: boolean) => document.activeElement!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', shiftKey, bubbles: true, cancelable: true }))

  expect(document.activeElement!.id).toBe('first')
  press(true)
  expect(document.activeElement!.id).toBe('selected') // not 'other': Tab cannot reach it
  press(false)
  expect(document.activeElement!.id).toBe('first')
})
