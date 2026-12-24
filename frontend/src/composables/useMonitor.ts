import { computed, reactive, ref, watch } from 'vue'
import { api, onEvent } from '../api'
import { readText, writeText } from '../lib/storage'
import { parseInterval, withSample, type ServerLoad } from '../models/monitorModel'
import type { LoadSampleEvent, TermStateEvent } from '../types'
import { useServers } from './useServers'

/** localStorage: seconds between two measurements, 0 = off. */
export const INTERVAL_KEY = 'jumpossh.monitorInterval'
/** Go forgets an ended session a moment after it has reported the end. */
const SETTLE_MS = 300

const interval = ref(parseInterval(readText(INTERVAL_KEY)))
/** Server id -> its load. Only connected servers that can be measured are here. */
const loads = reactive(new Map<string, ServerLoad>())

/**
 * One round of measurements. This page is the only clock: a hidden window does not ask, and then nothing
 * runs on the servers. A failure is not worth a message, the figures just stay as they are.
 */
async function poll() {
  if (interval.value === 0 || document.hidden) return
  const ids = useServers().servers.value.filter((s) => !s.noMonitor).map((s) => s.id)
  if (ids.length === 0) return loads.clear()
  try {
    const connected = new Set(await api.pollLoad(ids))
    for (const id of [...loads.keys()]) if (!connected.has(id)) loads.delete(id)
  } catch {
    /* the next round tries again */
  }
}

function handle(ev: LoadSampleEvent) {
  const sv = useServers().servers.value.find((s) => s.id === ev.server)
  if (interval.value === 0 || !sv || sv.noMonitor) return // switched off while the answer was on its way
  loads.set(ev.server, withSample(loads.get(ev.server), ev.sample))
}

/** Starts measuring (the main window: only it has the sidebar); returns the function that stops. */
function listen(): () => void {
  let timer: ReturnType<typeof setInterval> | undefined
  let soon: ReturnType<typeof setTimeout> | undefined
  const pollSoon = () => {
    clearTimeout(soon)
    soon = setTimeout(() => void poll(), SETTLE_MS)
  }
  const onVisible = () => void poll()
  const offs = [
    onEvent('monitor:sample', handle),
    onEvent('term:state', (ev: TermStateEvent) => ev.state !== 'connecting' && pollSoon()),
    watch(interval, (sec) => {
      clearInterval(timer)
      if (sec === 0) return loads.clear()
      timer = setInterval(() => void poll(), sec * 1000)
      void poll()
    }, { immediate: true }),
    // A server was switched on or off for measuring, or left the list.
    watch(() => useServers().servers.value.map((s) => `${s.id}${s.noMonitor ? '-' : '+'}`).join(), pollSoon),
  ]
  document.addEventListener('visibilitychange', onVisible)
  return () => {
    offs.forEach((off) => off())
    clearInterval(timer)
    clearTimeout(soon)
    document.removeEventListener('visibilitychange', onVisible)
  }
}

function setInterval_(seconds: number) {
  interval.value = parseInterval(String(seconds))
  writeText(INTERVAL_KEY, String(interval.value))
}

/** The load of the connected servers. Shared state. */
export function useMonitor() {
  return { interval: computed(() => interval.value), setInterval: setInterval_, listen, loadOf: (id: string) => loads.get(id) }
}
