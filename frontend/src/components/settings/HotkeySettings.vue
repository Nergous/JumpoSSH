<script setup lang="ts">
// The "Hotkeys" section of the settings: every action with its current combination, "Change" (capture
// mode: press the new combination), "Reset" per action and "Reset all". The rules are in hotkeyConfig.ts.
import { computed, nextTick, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useHotkeyBindings } from '../../composables/useHotkeyBindings'
import { captureFromEvent, heldModifiers, normalizeForAction, type AssignResult } from '../../models/hotkeyConfig'
import { displayComboFor, parseCombo, type Combo } from '../../models/hotkeys'

const { t } = useI18n()
const { rows, assign, swap, reset, resetAll } = useHotkeyBindings()

const root = ref<HTMLElement>()
/** The action that waits for a new combination. */
const capturing = ref<string | null>(null)
/** Modifiers held while capturing, as a live preview. */
const preview = ref('')
const problem = ref<{ id: string; text: string } | null>(null)
const conflict = ref<{ id: string; combo: Combo; text: string; swapHint: string; canSwap: boolean } | null>(null)
/** Result of the last change, for screen readers. */
const announcement = ref('')

const anyCustom = computed(() => rows.value.some((r) => r.customized))
const labelOf = (id: string) => t(rows.value.find((r) => r.id === id)?.label ?? id)

function focusChange(id: string) {
  void nextTick(() => root.value?.querySelector<HTMLElement>(`[data-change="${id}"]`)?.focus())
}

function onKey(e: KeyboardEvent) {
  // While capturing, every key belongs to the capture: it must not close the dialog (Escape) or move the focus (Tab).
  e.preventDefault()
  e.stopPropagation()
  e.stopImmediatePropagation()
  const id = capturing.value
  if (!id) return
  if (e.type === 'keyup') {
    preview.value = heldModifiers(e)
    return
  }
  if (e.repeat) return
  const bare = !e.ctrlKey && !e.altKey && !e.shiftKey && !e.metaKey
  const name = e.code || e.key
  if (bare && name === 'Escape') return stopCapture()
  if (bare && (name === 'Backspace' || name === 'Delete')) {
    assign(id, null)
    announcement.value = t('keys.removed', { action: labelOf(id) })
    return stopCapture()
  }
  const captured = captureFromEvent(e)
  if (captured === null) {
    preview.value = heldModifiers(e)
    return
  }
  if ('problem' in captured) {
    problem.value = { id, text: t(`keys.errors.${captured.problem}`) }
    preview.value = ''
    return
  }
  apply(id, captured.combo)
}

/** A click anywhere but on the buttons of the row being changed ends the capture. */
function onOutsideMouse(e: MouseEvent) {
  const target = e.target instanceof Element ? e.target : null
  if (!target?.closest('[data-capture-ui]')) stopCapture(false)
}

function startCapture(id: string) {
  stopCapture(false)
  problem.value = null
  conflict.value = null
  capturing.value = id
  preview.value = ''
  window.addEventListener('keydown', onKey, true)
  window.addEventListener('keyup', onKey, true)
  window.addEventListener('mousedown', onOutsideMouse, true)
  window.addEventListener('blur', onWindowBlur)
}

const onWindowBlur = () => stopCapture(false)

function stopCapture(refocus = true) {
  window.removeEventListener('keydown', onKey, true)
  window.removeEventListener('keyup', onKey, true)
  window.removeEventListener('mousedown', onOutsideMouse, true)
  window.removeEventListener('blur', onWindowBlur)
  const id = capturing.value
  capturing.value = null
  preview.value = ''
  if (id && refocus) focusChange(id)
}

onBeforeUnmount(() => stopCapture(false))

/** Reports a verdict of assign(): done, not allowed, or taken by another action. */
function handle(id: string, combo: Combo, result: AssignResult) {
  const row = rows.value.find((r) => r.id === id)
  if (result.status === 'ok') {
    problem.value = null
    conflict.value = null
    announcement.value = t('keys.changed', { action: labelOf(id), keys: row?.keys || t('keys.none') })
  } else if (result.status === 'invalid') {
    problem.value = { id, text: t(`keys.errors.${result.problem}`) }
  } else if (row) {
    const wanted = displayComboFor(row.def, normalizeForAction(row.def, combo))
    conflict.value = {
      id,
      combo,
      text: t('keys.conflict', { keys: wanted, actions: result.others.map((d) => `"${t(d.label)}"`).join(', ') }),
      swapHint: result.canSwap ? t('keys.swapHint', { keys: wanted, old: row.keys || t('keys.swapNone') }) : t('keys.noSwap'),
      canSwap: result.canSwap,
    }
  }
}

function apply(id: string, combo: Combo) {
  problem.value = null
  conflict.value = null
  const result = assign(id, combo)
  handle(id, combo, result)
  // A conflict keeps its own "Swap / Cancel" row; otherwise the capture is over.
  stopCapture(result.status !== 'conflict')
  if (result.status === 'conflict') void nextTick(() => root.value?.querySelector<HTMLElement>('[data-swap]')?.focus())
}

function onReset(id: string) {
  problem.value = null
  conflict.value = null
  const row = rows.value.find((r) => r.id === id)
  if (!row) return
  handle(id, parseCombo(row.def.defaultCombo), reset(id))
}

function onSwap() {
  const c = conflict.value
  if (!c) return
  if (swap(c.id, c.combo)) announcement.value = t('keys.changed', { action: labelOf(c.id), keys: rows.value.find((r) => r.id === c.id)?.keys || t('keys.none') })
  conflict.value = null
  focusChange(c.id)
}

function onCancelConflict() {
  const id = conflict.value?.id
  conflict.value = null
  if (id) focusChange(id)
}

function onResetAll() {
  stopCapture(false)
  problem.value = null
  conflict.value = null
  resetAll()
}
</script>

<template>
  <div ref="root" class="hk">
    <p class="hint">{{ t('keys.hint') }}</p>
    <p v-if="capturing" class="hint capture-hint" role="status">{{ t('keys.captureHint') }}</p>
    <table class="keys" :aria-label="t('keys.listLabel')">
      <thead>
        <tr>
          <th scope="col">{{ t('keys.action') }}</th>
          <th scope="col">{{ t('keys.shortcut') }}</th>
          <td />
        </tr>
      </thead>
      <tbody>
        <template v-for="row in rows" :key="row.id">
          <tr :class="{ active: capturing === row.id }" :data-action="row.id">
            <th scope="row">{{ t(row.label) }}</th>
            <td class="combo">
              <span v-if="capturing === row.id" class="capture">{{ preview || t('keys.press') }}</span>
              <kbd v-else-if="row.keys" :class="{ changed: row.customized }">{{ row.keys }}</kbd>
              <span v-else class="none">{{ t('keys.none') }}</span>
            </td>
            <td class="acts">
              <button
                v-if="capturing === row.id"
                type="button"
                class="mini"
                data-capture-ui
                :aria-label="t('keys.cancelFor', { action: t(row.label) })"
                @click="stopCapture()"
              >
                {{ t('keys.cancel') }}
              </button>
              <button
                v-else
                type="button"
                class="mini"
                data-capture-ui
                :data-change="row.id"
                :aria-label="t('keys.changeFor', { action: t(row.label) })"
                @click="startCapture(row.id)"
              >
                {{ t('keys.change') }}
              </button>
              <button
                type="button"
                class="mini"
                data-capture-ui
                :disabled="!row.customized"
                :title="t('keys.defaultIs', { keys: row.defaultKeys })"
                :aria-label="t('keys.resetFor', { action: t(row.label) })"
                @click="onReset(row.id)"
              >
                {{ t('keys.reset') }}
              </button>
            </td>
          </tr>
          <tr v-if="problem?.id === row.id" class="msg">
            <td colspan="3" class="err" role="alert">{{ problem.text }}</td>
          </tr>
          <tr v-if="conflict?.id === row.id" class="msg">
            <td colspan="3">
              <p class="err" role="alert">{{ conflict.text }}</p>
              <p class="hint">{{ conflict.swapHint }}</p>
              <div class="acts-row">
                <button v-if="conflict.canSwap" type="button" class="mini primary" data-swap data-capture-ui @click="onSwap">{{ t('keys.swap') }}</button>
                <button type="button" class="mini" data-capture-ui @click="onCancelConflict">{{ t('keys.cancel') }}</button>
              </div>
            </td>
          </tr>
        </template>
      </tbody>
    </table>
    <div class="foot">
      <button type="button" class="btn" :disabled="!anyCustom" @click="onResetAll">{{ t('keys.resetAll') }}</button>
    </div>
    <span class="sr-only" aria-live="polite">{{ announcement }}</span>
  </div>
</template>

<style scoped>
.hint { margin: 4px 0 8px; color: var(--muted); font-size: 12px; }
.capture-hint { color: var(--accent); }
.keys { width: 100%; border-collapse: collapse; font-size: 12px; }
.keys thead th { padding: 2px 8px 4px 0; color: var(--muted); font-weight: 600; text-align: left; }
.keys tbody th { padding: 4px 8px 4px 0; font-weight: 400; text-align: left; color: var(--muted); }
.keys td { padding: 4px 0; }
.keys tr.active th { color: var(--text); }
.combo { text-align: right; white-space: nowrap; }
.acts { width: 1%; padding-left: 12px; text-align: right; white-space: nowrap; }
.none { color: var(--muted); }
.capture { color: var(--accent); font: 11px var(--mono); }
.msg td { padding: 2px 0 8px; }
.msg p { margin: 2px 0; }
.err { color: var(--err); font-size: 12px; }
.acts-row { display: flex; gap: 6px; margin-top: 4px; }
.mini { margin-left: 4px; padding: 2px 10px; background: var(--panel-2); border: 1px solid var(--line); border-radius: var(--r-sm); font-size: 12px; }
.mini:hover:not(:disabled) { border-color: var(--muted); }
.mini:disabled { opacity: .4; cursor: default; }
.mini.primary { background: var(--accent); border-color: var(--accent); color: var(--accent-fg); }
.foot { margin-top: 10px; }
kbd { display: inline-block; margin-left: 4px; padding: 1px 6px; background: var(--panel-2); border: 1px solid var(--line); border-radius: 5px; font: 11px var(--mono); }
kbd.changed { border-color: var(--accent); color: var(--accent); }
</style>
