<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { api, errorText } from '../../api'
import {
  applyRevealed,
  canReveal,
  clearPassword,
  editPassword,
  endpointIssues,
  passwordView,
  undoClearPassword,
  type EndpointField,
  type EndpointRow,
} from '../../models/editorModel'
import AppIcon from '../ui/AppIcon.vue'
import SelectBox from '../ui/SelectBox.vue'

// Host, user, port, password, auth mode and key file of a server or a jump host.
// Mutates the row it is given; keyed by row in the parent so that `touched` is per row.
const props = defineProps<{ row: EndpointRow; hostLabel?: string }>()

const { t } = useI18n()
const uid = `ep${props.row.key}`
const touched = reactive(new Set<EndpointField>())
const revealError = ref('')
const busy = ref(false)

const authOptions = computed(() => [
  { value: '', label: t('editor.auth.auto') },
  { value: 'password', label: t('editor.auth.password') },
  { value: 'key', label: t('editor.auth.key') },
])

function bad(field: EndpointField): boolean {
  return touched.has(field) && endpointIssues(props.row).includes(field)
}

async function onEye() {
  const row = props.row
  revealError.value = ''
  if (canReveal(row)) {
    busy.value = true
    try {
      applyRevealed(row, await api.revealPassword(row.id))
    } catch (e) {
      revealError.value = `${t('editor.password.revealFailed')} ${errorText(e)}`
    } finally {
      busy.value = false
    }
  } else {
    row.show = !row.show
  }
}

function eyeLabel(): string {
  const row = props.row
  return canReveal(row) || !row.show ? t('editor.password.show') : t('editor.password.hide')
}
</script>

<template>
  <div class="fields">
    <label class="span2" :for="`${uid}-host`">
      {{ hostLabel ?? t('editor.field.host') }}
      <input
        :id="`${uid}-host`"
        v-model="row.host"
        class="field"
        :class="{ bad: bad('host') }"
        :aria-invalid="bad('host')"
        :placeholder="t('editor.ph.host')"
        autocomplete="off"
        spellcheck="false"
        @blur="touched.add('host')"
      >
    </label>
    <label :for="`${uid}-port`">
      {{ t('editor.field.port') }}
      <input
        :id="`${uid}-port`"
        v-model="row.port"
        class="field"
        :class="{ bad: bad('port') }"
        :aria-invalid="bad('port')"
        inputmode="numeric"
        :placeholder="t('editor.ph.port')"
        autocomplete="off"
        @blur="touched.add('port')"
      >
    </label>
    <label :for="`${uid}-user`">
      {{ t('editor.field.user') }}
      <input
        :id="`${uid}-user`"
        v-model="row.user"
        class="field"
        :class="{ bad: bad('user') }"
        :aria-invalid="bad('user')"
        :placeholder="t('editor.ph.user')"
        autocomplete="off"
        spellcheck="false"
        @blur="touched.add('user')"
      >
    </label>
    <div class="cell span2">
      <label :for="`${uid}-password`">{{ t('editor.field.password') }}</label>
      <div v-if="passwordView(row) === 'removing'" class="removing">
        <span>{{ t('editor.password.willRemove') }}</span>
        <button type="button" class="link" @click="undoClearPassword(row)">{{ t('editor.password.undo') }}</button>
      </div>
      <div v-else class="pw">
        <input
          :id="`${uid}-password`"
          :value="row.password"
          class="field"
          :type="row.show ? 'text' : 'password'"
          :placeholder="passwordView(row) === 'saved' ? t('editor.password.saved') : ''"
          autocomplete="new-password"
          spellcheck="false"
          @input="editPassword(row, ($event.target as HTMLInputElement).value)"
        >
        <button
          v-if="passwordView(row) === 'saved' || row.password !== ''"
          type="button"
          class="icon"
          :title="eyeLabel()"
          :aria-label="eyeLabel()"
          :aria-pressed="row.show"
          :disabled="busy"
          @click="onEye"
        >
          <AppIcon name="eye" :size="15" />
        </button>
        <button
          v-if="passwordView(row) === 'saved'"
          type="button"
          class="icon del"
          :title="t('editor.password.remove')"
          :aria-label="t('editor.password.remove')"
          @click="clearPassword(row)"
        >
          ×
        </button>
      </div>
      <p v-if="revealError" class="err">{{ revealError }}</p>
    </div>
    <div class="cell">
      <label :for="`${uid}-auth`">{{ t('editor.field.auth') }}</label>
      <SelectBox :id="`${uid}-auth`" v-model="row.auth" :options="authOptions" />
    </div>
    <div v-if="row.auth === 'key'" class="cell span2">
      <label :for="`${uid}-key`">{{ t('editor.field.keyPath') }}</label>
      <input
        :id="`${uid}-key`"
        v-model="row.keyPath"
        class="field"
        :placeholder="t('editor.ph.keyPath')"
        autocomplete="off"
        spellcheck="false"
      >
      <span class="hint">{{ t('editor.keyHint') }}</span>
    </div>
  </div>
</template>

<style scoped>
.fields { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) 110px; gap: 10px 12px; }
.span2 { grid-column: span 2; }
label { display: block; color: var(--muted); font-size: 12px; }
.field { display: block; margin-top: 4px; }
.field.bad { border-color: var(--err); }
.cell { min-width: 0; }
.pw { display: flex; align-items: center; gap: 4px; margin-top: 4px; }
.pw .field { margin-top: 0; }
.icon {
  flex: none;
  display: grid;
  place-items: center;
  width: 30px;
  height: 30px;
  padding: 0;
  background: none;
  border: 1px solid transparent;
  border-radius: var(--r-sm);
  color: var(--muted);
  font-size: 16px;
  line-height: 1;
}
.icon:hover:not(:disabled) { background: var(--panel-2); color: var(--text); }
.icon.del:hover:not(:disabled) { color: var(--err); }
.icon[aria-pressed="true"] { color: var(--accent); }
.removing { display: flex; align-items: center; gap: 10px; min-height: 34px; margin-top: 4px; color: var(--muted); font-size: 12px; }
.link { padding: 0; background: none; border: 0; color: var(--accent); text-decoration: underline; }
.hint { display: block; margin-top: 4px; font-size: 11px; }
.err { margin: 4px 0 0; color: var(--err); font-size: 12px; }
</style>
