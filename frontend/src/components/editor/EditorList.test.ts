import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { createApp, h, nextTick, reactive, type App } from 'vue'
import { i18n } from '../../i18n'
import { newHop, newRoute, newServer, type EditorState } from '../../models/editorModel'
import EditorRoutesTab from './EditorRoutesTab.vue'
import EditorServersTab from './EditorServersTab.vue'

const t = i18n.global.t
let app: App
let host: HTMLElement
let state: EditorState

const settle = async () => {
  for (let i = 0; i < 3; i++) await nextTick()
}
const names = () => [...host.querySelectorAll('[role="option"] .label')].map((x) => x.textContent)
const chosen = () => host.querySelector('[role="option"][aria-selected="true"] .label')?.textContent
const box = () => host.querySelector<HTMLInputElement>('input[type="search"]')!
const nameField = () => host.querySelector<HTMLInputElement>('.form input')!
const button = (label: string) => host.querySelector<HTMLButtonElement>(`.tools button[aria-label="${label}"]`)!
async function type(el: HTMLInputElement, text: string) {
  el.value = text
  el.dispatchEvent(new Event('input'))
  await settle()
}
let tab: InstanceType<typeof EditorServersTab>
async function mount(comp: typeof EditorServersTab | typeof EditorRoutesTab) {
  host = document.createElement('div')
  document.body.append(host)
  app = createApp({ render: () => h(comp, { state, ref: (x: unknown) => (tab = x as typeof tab) }) })
  app.use(i18n)
  app.mount(host)
  await settle()
}

beforeEach(() => {
  Element.prototype.scrollIntoView = () => {} // jsdom has none
  i18n.global.locale.value = 'en'
  const server = (name: string, address: string, tags = '', group = '') => ({ ...newServer(), id: name, name, host: address, user: 'root', tags, group })
  state = reactive({
    servers: [server('alpha', '10.0.0.1', 'web'), server('beta', '10.0.0.2', 'db', 'g'), server('gamma', '10.0.0.3', 'web'), server('delta', '10.0.0.4', 'db')],
    groups: [{ key: 900, id: 'g', name: 'Production', route: '', color: '', production: false }],
    routes: [{ ...newRoute(), name: 'office', hops: [{ ...newHop(), host: 'bastion.example.com' }] }, { ...newRoute(), name: 'home' }],
    defaultRoute: '', tagColors: {}, revision: '',
  }) as EditorState
})
afterEach(() => {
  app.unmount()
  host.remove()
})

describe('the list of servers in the editor', () => {
  it('opens at the server that was asked for, ready for typing', async () => {
    await mount(EditorServersTab)
    await tab.show('gamma', 'login')
    await settle()
    expect(chosen()).toBe('gamma')
    expect(document.activeElement).toBe(nameField())
    await tab.show('deleted meanwhile', 'login')
    expect(chosen()).toBe('gamma')
  })

  it('deletes a server with the button of its form and with the Delete key, down to an empty list', async () => {
    await mount(EditorServersTab)
    await tab.show('beta', 'login')
    host.querySelector<HTMLButtonElement>('button.delete')!.click()
    await settle()
    expect(state.servers.map((s) => s.name)).toEqual(['alpha', 'gamma', 'delta'])
    host.querySelector<HTMLElement>('[role="option"][aria-selected="true"]')!.focus()
    for (const left of [2, 1, 0]) {
      document.activeElement!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Delete', bubbles: true, cancelable: true }))
      await settle()
      expect(state.servers).toHaveLength(left)
    }
    expect(host.querySelector('button.delete')).toBeNull()
    expect(host.textContent).toContain(t('editor.servers.empty'))
  })

  it('the Delete key in a field of the form deletes no server', async () => {
    await mount(EditorServersTab)
    for (const el of [nameField(), box()]) el.dispatchEvent(new KeyboardEvent('keydown', { key: 'Delete', bubbles: true, cancelable: true }))
    await settle()
    expect(state.servers).toHaveLength(4)
  })
})

describe('the search of the server editor', () => {
  it('finds servers by name, address, tag and group, and selects the first one', async () => {
    await mount(EditorServersTab)
    for (const [text, want] of [['GAM', ['gamma']], ['root@10.0.0.2:22', ['beta']], ['web', ['alpha', 'gamma']], ['prod', ['beta']], ['web 0.3', ['gamma']]] as const) {
      await type(box(), text)
      expect(names(), text).toEqual(want)
      expect(names(), text).toContain(chosen())
      expect(nameField().value, text).toBe(chosen())
    }
    await type(box(), 'nothing like it')
    expect(host.querySelector('[role="status"]')!.textContent).toBe(t('sidebar.noMatches'))
    expect(button(t('editor.servers.remove')).disabled).toBe(true) // the form shows a server that the list does not
  })

  it('keeps the server in the list while its name is edited', async () => {
    await mount(EditorServersTab)
    await type(box(), 'gamma')
    await type(nameField(), 'renamed')
    expect(names()).toEqual(['renamed'])
    expect(chosen()).toBe('renamed')
  })

  it('goes on with a found server after one is deleted', async () => {
    await mount(EditorServersTab)
    await type(box(), 'db')
    expect(chosen()).toBe('beta')
    button(t('editor.servers.remove')).click()
    await settle()
    expect(state.servers.map((s) => s.name)).toEqual(['alpha', 'gamma', 'delta'])
    expect([names(), chosen()]).toEqual([['delta'], 'delta'])
    button(t('editor.servers.remove')).click()
    await settle()
    expect(names()).toEqual([])
    expect(button(t('editor.servers.remove')).disabled).toBe(true) // a hidden server is not deleted by accident
  })

  it('does not change the order during a search, and a new server ends it', async () => {
    await mount(EditorServersTab)
    await type(box(), 'web')
    expect([button(t('editor.list.up')).disabled, button(t('editor.list.down')).disabled]).toEqual([true, true])
    button(t('editor.servers.add')).click()
    await settle()
    expect(box().value).toBe('')
    expect(names()).toHaveLength(5)
    expect(document.activeElement).toBe(nameField())
  })

  it('Escape clears the search first and reaches the dialog only after that; Down enters the list', async () => {
    await mount(EditorServersTab)
    let closed = 0
    const onKey = (e: KeyboardEvent) => void (e.key === 'Escape' && closed++)
    document.addEventListener('keydown', onKey)
    const press = async (key: string) => {
      box().dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }))
      await settle()
    }
    await type(box(), 'delta')
    await press('ArrowDown')
    expect(document.activeElement?.textContent).toContain('delta')
    await press('Escape')
    expect([box().value, closed, names().length, chosen()]).toEqual(['', 0, 4, 'delta'])
    await press('Escape')
    expect(closed).toBe(1)
    document.removeEventListener('keydown', onKey)
  })

  it('finds routes by name and by their jump hosts', async () => {
    await mount(EditorRoutesTab)
    await type(box(), 'bastion')
    expect(names()).toEqual(['office'])
    await type(box(), 'home')
    expect([names(), chosen()]).toEqual([['home'], 'home'])
  })
})