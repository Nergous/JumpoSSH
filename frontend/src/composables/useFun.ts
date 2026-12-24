// Small extras around connecting: sounds, confetti after a series of failures, a game for the time a server
// is away. Every one can be switched off; none of them takes the keyboard or covers a message by itself.
import { reactive, readonly, ref } from 'vue'
import { onEvent } from '../api'
import { playChime } from '../lib/chime'
import { readJson, writeJson } from '../lib/storage'
import type { TermStateEvent } from '../types'
import { findSession, type Pane } from './sessions/state'

export const FUN_KEY = 'jumpossh.fun'

export interface FunSettings {
  /** Offer the game while a pane waits to reconnect. */
  game: boolean
  confetti: boolean
  soundConnected: boolean
  soundFailed: boolean
  /** 0 to 100. */
  volume: number
}

/** Sounds are off until somebody asks for them. */
const DEFAULTS: FunSettings = { game: true, confetti: true, soundConnected: false, soundFailed: false, volume: 40 }

export function cleanFun(raw: unknown): FunSettings {
  const r = (typeof raw === 'object' && raw !== null ? raw : {}) as Record<string, unknown>
  const flag = (k: 'game' | 'confetti' | 'soundConnected' | 'soundFailed') => (typeof r[k] === 'boolean' ? (r[k] as boolean) : DEFAULTS[k])
  const volume = typeof r.volume === 'number' && Number.isFinite(r.volume) ? Math.min(100, Math.max(0, Math.round(r.volume))) : DEFAULTS.volume
  return { game: flag('game'), confetti: flag('confetti'), soundConnected: flag('soundConnected'), soundFailed: flag('soundFailed'), volume }
}

const settings = reactive(cleanFun(readJson(FUN_KEY)))
function set(change: Partial<FunSettings>) {
  Object.assign(settings, cleanFun({ ...settings, ...change }))
  writeJson(FUN_KEY, settings)
}

/** Key of the pane that shows the game, or null. */
const gamePane = ref<string | null>(null)
/** Key of the pane that celebrates, or null. */
const party = ref<string | null>(null)
export const PARTY_MS = 2600
/** Several panes may connect at once: one sound is enough. */
const SOUND_GAP_MS = 400
let partyTimer: ReturnType<typeof setTimeout> | undefined
let lastSound = -Infinity

/** Failures of a pane in a row. */
const failures = new WeakMap<Pane, number>()

function celebrate(key: string) {
  clearTimeout(partyTimer)
  party.value = key
  partyTimer = setTimeout(() => (party.value = null), PARTY_MS)
}

function sound(chime: 'connected' | 'failed') {
  if (!(chime === 'connected' ? settings.soundConnected : settings.soundFailed)) return
  if (performance.now() - lastSound < SOUND_GAP_MS) return
  lastSound = performance.now()
  playChime(chime, settings.volume)
}

function onState(ev: TermStateEvent) {
  const pane = findSession(ev.id)?.pane
  if (!pane) return
  const failed = failures.get(pane) ?? 0
  if (ev.state === 'connected') {
    failures.delete(pane)
    sound('connected')
    if (failed >= 2 && settings.confetti) celebrate(pane.key)
  } else if (ev.state === 'failed' || ev.state === 'lost') {
    failures.set(pane, failed + 1)
    if (failed === 0) sound('failed') // the retries after it are no news
  }
}

export function useFun() {
  return {
    settings: readonly(settings), set, gamePane, party: readonly(party),
    test: () => playChime('connected', settings.volume),
    listen: () => onEvent('term:state', onState),
  }
}
