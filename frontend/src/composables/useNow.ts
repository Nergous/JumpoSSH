import { onBeforeUnmount, onMounted, ref } from 'vue'

const now = ref(Date.now())
let users = 0
let timer: ReturnType<typeof setInterval> | undefined

/**
 * A clock that ticks every `intervalMs` (default: a second) while at least one component uses it,
 * for live countdowns. One shared timer serves all users.
 */
export function useNow(intervalMs = 1000) {
  onMounted(() => {
    now.value = Date.now()
    if (users++ === 0) timer = setInterval(() => (now.value = Date.now()), intervalMs)
  })
  onBeforeUnmount(() => {
    if (--users === 0) {
      clearInterval(timer)
      timer = undefined
    }
  })
  return now
}
