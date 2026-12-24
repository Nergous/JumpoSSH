// What the program does with a failed connection attempt (reported by Go with a failure kind).
import type { FailureInfo, FailureKind, TermStateEvent } from '../types'

const KINDS: readonly FailureKind[] = ['other', 'network', 'timeout', 'auth', 'hostkey_changed', 'hostkey_rejected', 'interactive']

export function isFailureKind(value: unknown): value is FailureKind {
  return typeof value === 'string' && (KINDS as readonly string[]).includes(value)
}

/**
 * Whether an automatic attempt that failed is worth repeating: only when the network is the likely
 * culprit (or Go did not say why, for example the call itself was rejected). A wrong password, a
 * changed host key or a question that needs an answer will not fix themselves.
 */
export function retryableFailure(kind: FailureKind | undefined): boolean {
  return kind === undefined || kind === 'network' || kind === 'timeout'
}

/** The failure details of a `term:state` event (or of a rejected call: no event, kind "other"). */
export function failureFrom(message: string, ev?: Partial<TermStateEvent>): FailureInfo {
  return {
    kind: isFailureKind(ev?.kind) ? ev.kind : 'other',
    hop: ev?.hop ?? '',
    message,
    hostname: ev?.hostname ?? '',
    fingerprint: ev?.fingerprint ?? '',
    oldFingerprints: (ev?.oldFingerprints ?? '')
      .split(',')
      .map((x) => x.trim())
      .filter(Boolean),
    knownHosts: ev?.knownHosts ?? '',
  }
}
