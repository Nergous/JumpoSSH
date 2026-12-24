import { computed, ref } from 'vue'
import { readFlag, writeFlag } from '../lib/storage'
import { useServers } from './useServers'

export const BANNER_KEY_PREFIX = 'jumpossh.storageBannerDismissed.'

/** Reasons the program knows; anything else is treated like "unavailable". */
export type StorageReason = 'env' | 'unavailable'

export function normalizeReason(reason: string): StorageReason {
  return reason === 'env' ? 'env' : 'unavailable'
}

export const bannerKey = (reason: StorageReason) => `${BANNER_KEY_PREFIX}${reason}`

const dismissedVersion = ref(0) // bumps when a dismissal is stored, so the computed re-reads localStorage

/** Warning about passwords kept in servers.json in plain text (no system credential store). */
export function useStorageBanner() {
  const { storage, storageReason, storageError } = useServers()

  const reason = computed(() => normalizeReason(storageReason.value))
  const visible = computed(() => {
    void dismissedVersion.value
    return storage.value === 'file' && !readFlag(bannerKey(reason.value), false)
  })

  function dismiss() {
    writeFlag(bannerKey(reason.value), true)
    dismissedVersion.value++
  }

  return { visible, reason, error: storageError, dismiss }
}
