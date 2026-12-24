// "Follow terminal": the panel shows the folder the shell of the same session is in.
import { ref, watch } from 'vue'
import { readFlag, writeFlag } from '../../lib/storage'
import type { Sftp } from '../useSftp'

export const FOLLOW_KEY = 'jumpossh.sftpFollow'

const follow = ref(readFlag(FOLLOW_KEY, false))

function setFollow(on: boolean) {
  follow.value = on
  writeFlag(FOLLOW_KEY, on)
}

/** The switch, shared by every panel and the hotkey, and kept between runs. */
export function useSftpFollow() {
  return { follow, setFollow }
}

/** What following needs of the panel, unwrapped (the panel keeps its state in `reactive`). */
type Panel = Pick<Sftp, 'followTo'> & { ready: boolean; loading: boolean; path: string; pending: unknown; renaming: unknown; creating: unknown }

/**
 * Moves the panel after the terminal. It waits while a listing is on its way (a shell that reports a
 * hundred folders in a second causes one listing at a time, and the last one wins) and while the user is
 * asked something or types a name in the folder on screen. A folder the user opened by hand stays until
 * the shell goes somewhere else.
 */
export function followTerminal(s: Panel, cwd: () => string | null) {
  /** The report that was acted on last. */
  let seen: string | null = null
  watch(
    () => [follow.value, cwd(), s.ready && !s.loading, !!s.pending || !!s.renaming || !!s.creating] as const,
    ([on, dir, idle, busy]) => {
      if (!on) seen = null
      if (!on || !dir || !idle || busy || dir === seen) return
      seen = dir
      if (dir !== s.path) void s.followTo(dir)
    },
    { immediate: true },
  )
}