import { computed, ref } from 'vue'
import { assignBinding, HOTKEYS_KEY, isCustomized, normalizeForAction, normalizeOverrides, swapBindings, type AssignResult } from '../models/hotkeyConfig'
import { compileBindings, displayCombo, HOTKEYS, parseCombo, type Binding, type Combo, type HotkeyDef, type Overrides } from '../models/hotkeys'
import { readJson, removeKey, writeJson } from '../lib/storage'

/** The saved overrides; anything unreadable or no longer valid is dropped. */
export function loadOverrides(): Overrides {
  return normalizeOverrides(readJson(HOTKEYS_KEY))
}

// Shared by the whole app: every shortcut listener and every text that shows a shortcut reads this one state.
const overrides = ref<Overrides>(loadOverrides())
const bindings = computed(() => compileBindings(overrides.value))

function save(next: Overrides) {
  overrides.value = next
  if (Object.keys(next).length === 0) removeKey(HOTKEYS_KEY)
  else writeJson(HOTKEYS_KEY, next)
}

/** Reads the saved overrides again (after the storage was changed by hand, for example in a test). */
export function reloadHotkeys() {
  overrides.value = loadOverrides()
}

/** The live combinations right now, for code outside components (the dispatcher, the terminal key handler). */
export function activeBindings(): readonly Binding[] {
  return bindings.value
}

export interface HotkeyRow {
  def: HotkeyDef
  id: string
  /** i18n key of the action's description. */
  label: string
  /** The combination as shown ("Ctrl+Shift+S", "Alt+1…9"), "" when the action has no hotkey. */
  keys: string
  /** The default combination as shown. */
  defaultKeys: string
  /** Changed by the user (a custom combination or none). */
  customized: boolean
}

const defOf = (id: string) => HOTKEYS.find((d) => d.id === id)

/** The current hotkeys: what is bound, how to show it and how to change it. */
export function useHotkeyBindings() {
  const rows = computed<HotkeyRow[]>(() =>
    HOTKEYS.map((def) => ({
      def,
      id: def.id,
      label: def.label,
      keys: displayCombo(def, overrides.value),
      defaultKeys: displayCombo(def, {}),
      customized: isCustomized(def, overrides.value),
    })),
  )

  /** The combination of an action as shown, "" when it has none (or the id is unknown). */
  function keyText(id: string): string {
    const def = defOf(id)
    return def ? displayCombo(def, overrides.value) : ''
  }

  /** "Label (Ctrl+,)": a tooltip that quotes the current hotkey; just the label when the action has none. */
  function titleWith(label: string, id: string): string {
    const keys = keyText(id)
    return keys ? `${label} (${keys})` : label
  }

  /** Gives an action a combination (null = none). The verdict says when the combination is not allowed or is taken. */
  function assign(id: string, combo: Combo | null): AssignResult {
    const { result, overrides: next } = assignBinding(overrides.value, id, combo)
    if (result.status === 'ok') save(next)
    return result
  }

  /** Gives the combination to the action and the action's old combination to the one that used it. */
  function swap(id: string, combo: Combo): boolean {
    const def = defOf(id)
    if (!def) return false
    const next = swapBindings(overrides.value, def, normalizeForAction(def, combo))
    if (!next) return false
    save(next)
    return true
  }

  /** Back to the default combination (a conflict is reported when another action took it meanwhile). */
  function reset(id: string): AssignResult {
    const def = defOf(id)
    if (!def) return { status: 'invalid', problem: 'unsupported' }
    if (!isCustomized(def, overrides.value)) return { status: 'ok' }
    return assign(id, parseCombo(def.defaultCombo))
  }

  function resetAll() {
    save({})
  }

  return { overrides, rows, keyText, titleWith, assign, swap, reset, resetAll }
}
