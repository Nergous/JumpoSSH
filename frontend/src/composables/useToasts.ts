import { ref } from 'vue'
import { errorText } from '../lib/utils'

export type ToastKind = 'error' | 'info'

export interface Toast {
  id: number
  kind: ToastKind
  text: string
}

/** A toast disappears by itself after this long (errors stay longer to be read). */
export const TOAST_MS = 5000
export const TOAST_ERROR_MS = 9000
const MAX_TOASTS = 5

const toasts = ref<Toast[]>([])
const timers = new Map<number, ReturnType<typeof setTimeout>>()
let nextId = 1

export function dismissToast(id: number) {
  clearTimeout(timers.get(id))
  timers.delete(id)
  toasts.value = toasts.value.filter((x) => x.id !== id)
}

export function clearToasts() {
  for (const id of [...timers.keys()]) dismissToast(id)
  toasts.value = []
}

/** Shows a short message in the corner; an identical visible message is refreshed, not repeated. */
export function pushToast(text: string, kind: ToastKind = 'error'): number {
  const same = toasts.value.find((x) => x.text === text && x.kind === kind)
  if (same) dismissToast(same.id)
  const id = nextId++
  toasts.value = [...toasts.value, { id, kind, text }].slice(-MAX_TOASTS)
  timers.set(id, setTimeout(() => dismissToast(id), kind === 'error' ? TOAST_ERROR_MS : TOAST_MS))
  return id
}

export interface SafeOptions {
  /** Swallow the failure without a toast (background chatter such as resize and ack). */
  quiet?: boolean
}

/**
 * Awaits a Go call and never rejects: a failure becomes a visible toast ("label: reason") and the
 * result is undefined. Pass a function so a synchronous throw (no bridge) is caught too.
 */
export async function safe<T>(call: Promise<T> | (() => Promise<T>), label = '', options: SafeOptions = {}): Promise<T | undefined> {
  try {
    return await (typeof call === 'function' ? call() : call)
  } catch (e) {
    if (!options.quiet) pushToast(label ? `${label}: ${errorText(e)}` : errorText(e))
    return undefined
  }
}

export function useToasts() {
  return { toasts, pushToast, dismissToast, safe }
}
