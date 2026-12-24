import { afterEach, describe, expect, it } from 'vitest'
import { createApp, h, nextTick, ref, type App } from 'vue'
import { i18n } from '../../i18n'
import { messages } from '../../i18n/messages'
import { HOST_COLORS } from '../../models/hostColors'
import ColorSwatches from './ColorSwatches.vue'

let app: App | null = null
let host: HTMLElement

function mount(initial: string) {
  const value = ref(initial)
  host = document.createElement('div')
  document.body.appendChild(host)
  app = createApp({
    render: () => [
      h(ColorSwatches, { modelValue: value.value, label: 'Color of web', noneLabel: 'No color', 'onUpdate:modelValue': (c: string) => (value.value = c) }),
      h(ColorSwatches, { modelValue: '', label: 'Color of db', noneLabel: 'No color' }),
    ],
  })
  app.use(i18n)
  app.mount(host)
  return value
}

afterEach(() => {
  app?.unmount()
  app = null
  host.remove()
})

describe('ColorSwatches', () => {
  const radios = (group = 0) => [...host.querySelectorAll('[role="radiogroup"]')[group]!.querySelectorAll<HTMLInputElement>('input[type="radio"]')]

  it('offers "none" and every colour, each with a name a screen reader can say', () => {
    mount('teal')
    i18n.global.locale.value = 'en'
    expect(host.querySelector('[role="radiogroup"]')!.getAttribute('aria-label')).toBe('Color of web')
    expect(radios().map((r) => r.value)).toEqual(['', ...HOST_COLORS])
    expect(radios().map((r) => r.getAttribute('aria-label'))).toEqual(['No color', ...HOST_COLORS.map((c) => messages.en.identity.colors[c])])
    expect(radios().filter((r) => r.checked).map((r) => r.value)).toEqual(['teal'])
  })

  it('reports the choice and follows the value it is given', async () => {
    const value = mount('')
    const red = radios().find((r) => r.value === 'red')!
    red.checked = true
    red.dispatchEvent(new Event('change', { bubbles: true }))
    await nextTick()
    expect(value.value).toBe('red')
    expect(radios().filter((r) => r.checked).map((r) => r.value)).toEqual(['red'])
    value.value = ''
    await nextTick()
    expect(radios().filter((r) => r.checked).map((r) => r.value)).toEqual([''])
  })

  it('two pickers on one screen do not share their radio buttons', () => {
    mount('red')
    expect(radios(0)[0]!.name).not.toBe('')
    expect(radios(0)[0]!.name).not.toBe(radios(1)[0]!.name)
    expect(radios(1).filter((r) => r.checked).map((r) => r.value)).toEqual([''])
  })
})