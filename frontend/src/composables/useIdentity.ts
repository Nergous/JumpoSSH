import { computed, ref } from 'vue'
import { distinctColors, hostColorVar, identityOf, stripeBackground, type Identity } from '../models/hostColors'
import { readFlag, writeFlag } from '../lib/storage'
import type { ServerView } from '../types'
import { useServers } from './useServers'

/** localStorage flag: "1" = the terminal background takes a light shade of the server's colour. Off by default. */
export const TINT_KEY = 'jumpossh.termTint'

const tint = ref(readFlag(TINT_KEY, false))

/**
 * How servers are marked (colour, production) as the saved list has it now, for the tabs and panes that
 * keep the server they were opened with.
 */
export function useIdentity() {
  const { servers } = useServers()

  /** The mark of a server; reactive when called in a template or a computed. */
  const identity = (s: ServerView): Identity => identityOf(s, servers.value)
  /** The CSS colour of a server's mark, or undefined. */
  const colorOf = (s: ServerView): string | undefined => hostColorVar(identity(s).color)
  /** The stripe of a tab with these servers in its panes (see stripeBackground). */
  const stripeOf = (list: readonly ServerView[]): string | undefined => stripeBackground(distinctColors(list.map(identity)))
  /** The production servers among these, without repeats. */
  const productionOf = (list: readonly ServerView[]): ServerView[] => {
    const seen = new Set<string>()
    return list.filter((s) => identity(s).production && !seen.has(s.id) && !!seen.add(s.id))
  }

  function setTint(value: boolean) {
    tint.value = value
    writeFlag(TINT_KEY, value)
  }

  return { identity, colorOf, stripeOf, productionOf, tint: computed(() => tint.value), setTint }
}