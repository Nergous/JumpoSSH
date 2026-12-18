import { ref } from 'vue'

export interface AskOptions {
  title: string
  /** Explanation under the title (plain text). */
  text?: string
  /** The label of the confirming button. */
  confirm: string
  /** Red confirming button; the cancel button has the focus so that a stray Enter does nothing. */
  danger?: boolean
  /** With this, the dialog asks for a line of text and resolves to it. */
  input?: { label: string; value?: string; placeholder?: string }
}

export interface AskRequest extends AskOptions {
  /** Resolves with the typed text ('' for a plain confirmation) or null when cancelled. */
  resolve: (value: string | null) => void
}

const current = ref<AskRequest | null>(null)

function ask(options: AskOptions): Promise<string | null> {
  // A second question while one is open cancels the first: only one dialog is ever visible.
  current.value?.resolve(null)
  return new Promise((resolve) => {
    current.value = { ...options, resolve }
  })
}

function answer(value: string | null) {
  const req = current.value
  current.value = null
  req?.resolve(value)
}

/** Small questions of the program: "delete this?" and "name of the new tag". Drawn by AskDialog.vue. */
export function useAsk() {
  /** true when confirmed. */
  const confirm = async (options: Omit<AskOptions, 'input'>) => (await ask(options)) !== null
  /** The typed text (trimmed), or null when cancelled or left empty. */
  const input = async (options: AskOptions & { input: NonNullable<AskOptions['input']> }) => {
    const v = (await ask(options))?.trim()
    return v ? v : null
  }
  return { current, answer, confirm, input }
}
