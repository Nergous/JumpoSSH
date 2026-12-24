import { computed, reactive, ref } from 'vue'
import { api } from '../api'
import { t } from '../i18n'
import { builtinValues, encode, expand, findSnippets, isSecretName, looksDestructive, offeredFor, runsAnyway, variablesOf, type Values } from '../models/snippetModel'
import type { Snippet } from '../types'
import { activeKey, tabs, type Pane } from './sessions/state'
import { useBroadcast } from './useBroadcast'
import { useIdentity } from './useIdentity'
import { pushToast, safe } from './useToasts'

const list = ref<Snippet[]>([])
const pickerOpen = ref(false)
const managerOpen = ref(false)

/** A snippet on its way to terminals that needs the user first: values, a choice of panes, or a "yes". */
export interface SendRequest {
  snippet: Snippet
  /** The panes chosen at the start. */
  panes: Pane[]
}
const request = ref<SendRequest | null>(null)

/** What was typed for a variable last time, for this run of the program only; secrets are never kept. */
const remembered = reactive(new Map<string, string>())

const live = (p: Pane) => p.status === 'connected' && !p.ended && !p.disposed && p.sid !== null
const activeTab = computed(() => tabs.value.find((x) => x.key === activeKey.value) ?? null)
const activePane = computed(() => activeTab.value?.panes.find((p) => p.key === activeTab.value!.activePane) ?? null)

/** Every pane of this window with a connection, those of the visible tab first. */
const livePanes = computed(() => {
  const mine = activeTab.value
  return [...(mine ? [mine] : []), ...tabs.value.filter((x) => x !== mine)].flatMap((x) => x.panes).filter(live)
})

/** The program in the pane takes a paste as one piece (bracketed paste mode). */
export const marksPastes = (p: Pane) => p.term.modes?.bracketedPasteMode === true

async function load() {
  const got = await safe(() => api.snippets())
  if (got) list.value = got
}

/** Stores a snippet; throws what Go says about a bad one, for the form to show. */
async function save(s: Snippet): Promise<Snippet> {
  const saved = await api.saveSnippet(s)
  await load()
  return saved
}

async function remove(id: string) {
  await safe(() => api.deleteSnippet(id))
  await load()
}

/** Where a snippet goes: the focused pane, and with it the others that get its typing while input is broadcast. */
function defaultPanes(): Pane[] {
  const tab = activeTab.value
  const pane = activePane.value
  if (!tab || !pane || !live(pane)) return []
  const { isOn, takesPart, receivers } = useBroadcast()
  return isOn(tab) && takesPart(tab, pane) ? receivers(tab) : [pane]
}

/** The reasons to stop and ask before sending; none: it goes at once. */
function needsAnswer(s: Snippet, panes: readonly Pane[]): boolean {
  return (
    s.confirm ||
    panes.length !== 1 ||
    variablesOf(s.text).length > 0 ||
    looksDestructive(s.text) ||
    useIdentity().productionOf(panes.map((p) => p.server)).length > 0 ||
    panes.some((p) => runsAnyway(s.text, s.run, marksPastes(p)))
  )
}

/** Sends a snippet to the focused pane, through the dialog when there is something to ask or `choose` is set. */
function start(s: Snippet, choose = false) {
  pickerOpen.value = false
  const panes = defaultPanes()
  if (panes.length === 0) {
    pushToast(t('snippets.noTerminal'), 'info')
    return
  }
  if (choose || needsAnswer(s, panes)) request.value = { snippet: s, panes }
  else send(s, panes, {}, s.run)
}

/** The text a pane gets. */
function textFor(s: Snippet, pane: Pane, values: Values, now = new Date()): string {
  return expand(s.text, { ...values, ...builtinValues(pane.server, now) })
}

/** Writes to the panes themselves, past the broadcast: which panes get it was decided already. */
function send(s: Snippet, panes: readonly Pane[], values: Values, run: boolean) {
  const now = new Date()
  for (const pane of panes) if (live(pane)) pane.input.push(encode(textFor(s, pane, values, now), run, marksPastes(pane)))
  for (const [name, value] of Object.entries(values)) if (!isSecretName(name)) remembered.set(name, value)
  cancel()
}

/** Closes the dialog; the keyboard goes back to the terminal. */
function cancel() {
  request.value = null
  activePane.value?.term.focus()
}

/** Snippets for the picker: those offered for the server of the focused pane. */
function offered(query: string): Snippet[] {
  return findSnippets(list.value.filter((s) => offeredFor(s, activePane.value?.server ?? null)), query)
}

// Another window may have changed the list: it is read again each time it is shown.
function openPicker() {
  pickerOpen.value = true
  void load()
}
function openManager() {
  pickerOpen.value = false
  managerOpen.value = true
  void load()
}

/** The library of saved commands and the way of one of them into the terminals. Shared state. */
export function useSnippets() {
  return { list, load, save, remove, offered, pickerOpen, openPicker, managerOpen, openManager, request, start, send, cancel, textFor, livePanes, remembered }
}
