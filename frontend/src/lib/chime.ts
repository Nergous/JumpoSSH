// Two short sounds made on the spot (no files): up for "connected", down for "something went wrong".

export type Chime = 'connected' | 'failed'

const NOTES: Record<Chime, number[]> = { connected: [523.25, 783.99], failed: [329.63, 220] }
const NOTE_S = 0.13

let context: AudioContext | undefined

/** volume: 0 to 100. A computer without sound stays silent. */
export function playChime(chime: Chime, volume: number) {
  if (volume <= 0) return
  try {
    context ??= new AudioContext()
    void context.resume()
    const start = context.currentTime + 0.02
    NOTES[chime].forEach((frequency, i) => {
      const at = start + i * NOTE_S
      const tone = context!.createOscillator()
      const gain = context!.createGain()
      tone.frequency.value = frequency
      // Hearing is not linear, and a loud beep in headphones is no fun: a quarter of full scale at most.
      gain.gain.setValueAtTime(0, at)
      gain.gain.linearRampToValueAtTime((volume / 100) ** 2 / 4, at + 0.01)
      gain.gain.exponentialRampToValueAtTime(0.0001, at + NOTE_S * 2)
      tone.connect(gain).connect(context!.destination)
      tone.start(at)
      tone.stop(at + NOTE_S * 2)
    })
  } catch {
    /* no audio device */
  }
}
