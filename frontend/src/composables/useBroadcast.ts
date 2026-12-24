import { reactive, ref, watch } from 'vue'
import { t } from '../i18n'
import { readFlag, writeFlag } from '../lib/storage'
import { inputFor, isTerminalReply, pastedLines } from '../models/broadcastModel'
import { setInputRouter } from './sessions/connection'
import { activeKey, tabs, type Pane, type Tab } from './sessions/state'
import { useAsk } from './useAsk'
import { useIdentity } from './useIdentity'
import { pushToast } from './useToasts'

// Broadcast input: what the user types in one pane of a tab is sent to the other panes of that tab that
// take part (like "synchronize-panes" of tmux). The state lives here, not in the tab: it is a mode of
// this window that never survives a restart or a move of the tab to another window.

export const AUTO_OFF_KEY = 'jumpossh.broadcastAutoOff'

/** Tab key -> keys of the panes that take part. A tab without an entry does not broadcast. */
const groups = reactive(new Map<string, Set<string>>())
const autoOff = ref(readFlag(AUTO_OFF_KEY, true))

/** A paste with line breaks that waits for the user's word. */
export interface PasteQuestion {
  tabKey: string
  /** The pane the paste was made in. */
  source: Pane
  data: string
  lines: number
  /** How many panes would get it. */
  panes: number
}
const pasteQuestion = ref<PasteQuestion | null>(null)

const tabOf = (pane: Pane) => tabs.value.find((x) => x.panes.some((p) => p.key === pane.key)) ?? null
const live = (pane: Pane) => pane.status === 'connected' && !pane.ended && !pane.disposed && pane.sid !== null

function isOn(tab: Tab | null | undefined): boolean {
  return !!tab && groups.has(tab.key)
}

function takesPart(tab: Tab, pane: Pane): boolean {
  return groups.get(tab.key)?.has(pane.key) ?? false
}

/** The panes that would get the input now: those that take part and have a live connection. */
function receivers(tab: Tab): Pane[] {
  const set = groups.get(tab.key)
  return set ? tab.panes.filter((p) => set.has(p.key) && live(p)) : []
}

function turnOff(tab: Tab | { key: string }, reason = '') {
  if (!groups.delete(tab.key)) return
  if (pasteQuestion.value?.tabKey === tab.key) pasteQuestion.value = null
  if (reason) pushToast(reason, 'info')
}

/** The user must agree before the input starts to reach a production server. */
async function agreeToProduction(panes: readonly Pane[], confirm: string): Promise<boolean> {
  const { productionOf } = useIdentity()
  const names = productionOf(panes.map((p) => p.server)).map((s) => s.name)
  if (names.length === 0) return true
  return useAsk().confirm({ title: t('broadcast.prodTitle'), text: t('broadcast.prodText', { names: names.join(', ') }), confirm, danger: true })
}

/** Turns broadcast on for every pane the tab has now. A pane opened later joins only when it is included. */
async function turnOn(tab: Tab): Promise<boolean> {
  if (tab.panes.length < 2 || isOn(tab)) return false
  const keys = tab.panes.map((p) => p.key)
  if (!(await agreeToProduction(tab.panes, t('broadcast.prodConfirm')))) return false
  // The tab may have changed while the question was open.
  const still = tab.panes.filter((p) => keys.includes(p.key))
  if (still.length < 2 || !tabs.value.some((x) => x.key === tab.key)) return false
  groups.set(tab.key, new Set(still.map((p) => p.key)))
  return true
}

async function toggle(tab: Tab | null) {
  if (!tab) return
  if (isOn(tab)) turnOff(tab)
  else await turnOn(tab)
}

/** Includes a pane in the broadcast of its tab or leaves it out. Fewer than two panes: nothing to broadcast. */
async function setPane(tab: Tab, pane: Pane, on: boolean) {
  const set = groups.get(tab.key)
  if (!set || set.has(pane.key) === on) return
  if (!on) {
    set.delete(pane.key)
    if (set.size < 2) turnOff(tab, t('broadcast.offFew'))
    return
  }
  if (!(await agreeToProduction([pane], t('broadcast.prodInclude')))) return
  if (tab.panes.some((p) => p.key === pane.key)) groups.get(tab.key)?.add(pane.key)
}

function send(tab: Tab, source: Pane, data: string) {
  for (const pane of receivers(tab)) {
    pane.input.push(pane.key === source.key ? data : inputFor(data, pane.term.modes?.bracketedPasteMode === true))
  }
}

/**
 * The input router of the panes (see connection.ts). Input is repeated only when it comes from the pane
 * that has the keyboard, in the visible tab: the answers a terminal gives by itself come from any pane
 * at any time and must stay in their own.
 */
function route(source: Pane, data: string): boolean {
  if (groups.size === 0) return false
  const tab = tabOf(source)
  if (!tab || tab.key !== activeKey.value || tab.activePane !== source.key || !takesPart(tab, source)) return false
  if (isTerminalReply(data)) return false
  const to = receivers(tab)
  if (to.length < 2 || !to.some((p) => p.key === source.key)) return false
  const lines = pastedLines(data)
  if (lines > 0) {
    // Several commands at once in several servers: ask first, and keep the paste until the answer.
    pasteQuestion.value = { tabKey: tab.key, source, data, lines, panes: to.length }
    return true
  }
  send(tab, source, data)
  return true
}
setInputRouter(route)

/** The answer to the paste question: into every pane, into the pane it was made in, or nowhere. */
function answerPaste(choice: 'all' | 'here' | 'cancel') {
  const q = pasteQuestion.value
  pasteQuestion.value = null
  if (!q || choice === 'cancel' || q.source.disposed || !live(q.source)) return
  const tab = tabs.value.find((x) => x.key === q.tabKey)
  if (choice === 'all' && tab && isOn(tab)) send(tab, q.source, q.data)
  else if (choice === 'here') q.source.input.push(q.data)
}

// Leaving the tab ends the broadcast (unless the user asked to keep it): coming back an hour later and
// typing into four servers at once is how accidents happen.
watch(activeKey, (key) => {
  if (!autoOff.value) return
  for (const tabKey of [...groups.keys()]) if (tabKey !== key) turnOff({ key: tabKey }, t('broadcast.offLeft'))
})

// A closed pane or tab.
watch(
  () => tabs.value.map((x) => `${x.key}:${x.panes.map((p) => p.key).join(',')}`).join('|'),
  () => {
    for (const [tabKey, set] of [...groups]) {
      const tab = tabs.value.find((x) => x.key === tabKey)
      if (!tab) {
        turnOff({ key: tabKey })
        continue
      }
      const gone = [...set].filter((k) => !tab.panes.some((p) => p.key === k))
      if (gone.length === 0) continue
      for (const k of gone) set.delete(k)
      if (autoOff.value) turnOff(tab, t('broadcast.offClosed'))
      else if (set.size < 2) turnOff(tab, t('broadcast.offFew'))
    }
  },
)

/** Broadcast input of the tabs of this window. Shared state. */
export function useBroadcast() {
  function setAutoOff(value: boolean) {
    autoOff.value = value
    writeFlag(AUTO_OFF_KEY, value)
  }
  return { isOn, takesPart, receivers, toggle, turnOn, turnOff, setPane, pasteQuestion, answerPaste, autoOff, setAutoOff }
}