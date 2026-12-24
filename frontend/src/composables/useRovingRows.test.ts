import { expect, it } from 'vitest'
import { createApp, defineComponent, h, nextTick, ref } from 'vue'
import { useRovingRows } from './useRovingRows'

it('the list is one stop of the Tab key', async () => {
  const names = ref(['a', 'b', 'c'])
  const List = defineComponent({
    setup() {
      const list = ref<HTMLElement>()
      useRovingRows(list, '.row')
      return () => h('div', { ref: list }, names.value.map((n) => h('div', { class: 'row', key: n }, [h('div', { role: 'option', tabindex: 0, id: n }), h('button')])))
    },
  })
  const host = document.body.appendChild(document.createElement('div'))
  const app = createApp(List)
  app.mount(host)
  const stops = () => [...host.querySelectorAll<HTMLElement>('[role="option"], button')].filter((x) => x.tabIndex === 0).map((x) => x.parentElement!.firstElementChild!.id)
  expect(stops()).toEqual(['a', 'a'])
  host.querySelector<HTMLElement>('#b')!.focus()
  expect(stops()).toEqual(['b', 'b'])
  names.value = ['c', 'd'] // the current row is gone
  await nextTick()
  await Promise.resolve()
  expect(stops()).toEqual(['c', 'c'])
  app.unmount()
  host.remove()
})
