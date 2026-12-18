import type { Ref } from 'vue'
import type { SftpEntry } from '../../types'

export type Translate = (key: string, params?: Record<string, unknown>) => string

/** A question the panel asks before doing something destructive. */
export type Pending =
  | { kind: 'delete'; entries: SftpEntry[] }
  | { kind: 'overwrite'; dir: string; paths: string[]; existing: string[] }

/** What the parts of one file panel (navigation, edits, transfers) share. */
export interface SftpCore {
  sid: string
  t: Translate
  entries: Ref<SftpEntry[]>
  path: Ref<string>
  ready: Ref<boolean>
  pending: Ref<Pending | null>
  /** Shows the error banner; `retry` is what its Retry button runs. */
  fail(e: unknown, retry: (() => Promise<unknown>) | null): void
  /** Lists the current directory again (silently: no spinner, no error clearing). */
  refresh(silent?: boolean): Promise<boolean>
  isDisposed(): boolean
}
