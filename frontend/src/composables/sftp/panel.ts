import { inject, provide, type InjectionKey, type Reactive } from 'vue'
import type { Sftp } from '../useSftp'

/** The state of one SFTP panel as its components see it (refs unwrapped). */
export type SftpPanelState = Reactive<Sftp>

const KEY: InjectionKey<SftpPanelState> = Symbol('sftp-panel')

/** Called by SftpPanel.vue: shares the panel's state with the components it is made of. */
export function provideSftpPanel(state: SftpPanelState) {
  provide(KEY, state)
}

/** The state of the panel a component belongs to (toolbar, file list, status bar). */
export function useSftpPanel(): SftpPanelState {
  const state = inject(KEY)
  if (!state) throw new Error('useSftpPanel() is used outside of SftpPanel')
  return state
}
