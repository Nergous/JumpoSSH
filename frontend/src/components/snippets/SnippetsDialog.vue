<script setup lang="ts">
// The library of saved commands: the list on the left, the chosen one as a form on the right.
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { errorText } from '../../api'
import { useAsk } from '../../composables/useAsk'
import { useServers } from '../../composables/useServers'
import { useSnippets } from '../../composables/useSnippets'
import { sendStep } from '../../models/macroModel'
import { findSnippets, looksLikeSecret, textOf } from '../../models/snippetModel'
import type { Snippet } from '../../types'
import ModalPanel from '../ui/ModalPanel.vue'
import MacroSteps from './MacroSteps.vue'

const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()
const { list, save, remove, draft } = useSnippets()
const { servers, groups, load: loadServers, loaded } = useServers()
const ask = useAsk()

/** Written here: double braces inside a template expression would end it. */
const EXAMPLES = { ask: '{{service}}', host: '{{host}}', user: '{{user}}', date: '{{date}}' }
const SECRET_EXAMPLE = '{{password}}'

const query = ref('')
const rows = computed(() => findSnippets(list.value, query.value))
const form = ref<Snippet | null>(null)
const tagText = ref('')
const limited = ref(false)
const macro = ref(false)
const error = ref('')
const busy = ref(false)
const nameField = ref<HTMLInputElement>()
/** The form as it was opened, to notice changes. */
let opened = ''

// A window that shows only a moved tab has not read the servers yet.
onMounted(() => {
  if (!loaded.value) void loadServers()
})

const content = () => JSON.stringify([form.value, tagText.value, limited.value, macro.value])

/** How many servers and groups of the snippet were deleted. They stay in it: see catalog.Snippet in Go. */
const lost = computed(() => {
  const f = form.value
  if (!f) return 0
  return f.servers.filter((id) => !servers.value.some((s) => s.id === id)).length + f.groups.filter((id) => !groups.value.some((g) => g.id === id)).length
})

async function mayLeave(): Promise<boolean> {
  if (form.value === null || content() === opened) return true
  return ask.confirm({ title: t('snippets.edit.leaveTitle'), text: t('snippets.edit.leaveText'), confirm: t('snippets.edit.leave'), danger: true })
}

function show(s: Snippet) {
  form.value = { ...s, tags: [...s.tags], servers: [...s.servers], groups: [...s.groups], steps: s.steps.map((x) => ({ ...x })) }
  macro.value = s.steps.length > 0
  tagText.value = s.tags.join(', ')
  limited.value = s.servers.length + s.groups.length > 0
  error.value = ''
  opened = content()
}
async function open(s: Snippet) {
  if (form.value?.id !== s.id && (await mayLeave())) show(s)
}
async function add() {
  if (!(await mayLeave())) return
  show({ id: '', name: '', text: '', tags: [], run: true, confirm: false, servers: [], groups: [], steps: [] })
  await nextTick()
  nameField.value?.focus()
}
// A recorded macro is a new form with something in it: closing asks.
watch(draft, (d) => {
  if (!d) return
  show(d)
  opened = ''
  draft.value = null
}, { immediate: true })

/** The first step of a command that becomes a macro is the command. */
function setMacro(on: boolean) {
  const f = form.value
  if (!f) return
  macro.value = on
  if (on && f.steps.length === 0) f.steps = (f.text || ' ').split('\n').map((x) => sendStep(x.trim(), f.run))
}
function flip(ids: string[], id: string) {
  const i = ids.indexOf(id)
  if (i < 0) ids.push(id)
  else ids.splice(i, 1)
}

async function store() {
  const f = form.value
  if (!f) return
  if (limited.value && f.servers.length + f.groups.length === 0) {
    error.value = t('snippets.edit.chooseWhere')
    return
  }
  busy.value = true
  error.value = ''
  try {
    show(await save({ ...f, text: macro.value ? '' : f.text, steps: macro.value ? f.steps : [], tags: tagText.value.split(','), servers: limited.value ? f.servers : [], groups: limited.value ? f.groups : [] }))
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = false
  }
}
async function drop() {
  const f = form.value
  if (!f?.id) return
  if (!(await ask.confirm({ title: t('snippets.edit.deleteTitle'), text: f.name, confirm: t('snippets.edit.delete'), danger: true }))) return
  await remove(f.id)
  form.value = null
}
async function close() {
  if (await mayLeave()) emit('close')
}
</script>

<template>
  <ModalPanel :title="t('snippets.title')" width="min(860px, 94vw)" name="snippets" :close-on-backdrop="false" @close="close">
    <div class="cols">
      <div class="side">
        <div class="top">
          <input v-model="query" class="field" type="search" :placeholder="t('snippets.search')" :aria-label="t('snippets.search')">
          <button type="button" class="btn add" @click="add">{{ t('snippets.edit.add') }}</button>
        </div>
        <ul class="list">
          <li v-for="s in rows" :key="s.id">
            <button type="button" class="row" :class="{ on: form?.id === s.id }" :aria-current="form?.id === s.id" @click="open(s)">
              <span class="name">{{ s.name }}</span>
              <span class="tags">{{ s.tags.join(', ') }}</span>
            </button>
          </li>
        </ul>
        <p v-if="rows.length === 0" class="hint">{{ list.length === 0 ? t('snippets.empty') : t('snippets.none') }}</p>
      </div>

      <form v-if="form" class="form" @submit.prevent="store">
        <label>{{ t('snippets.edit.name') }}<input ref="nameField" v-model="form.name" class="field" maxlength="100" autocomplete="off"></label>
        <div class="type" role="radiogroup" :aria-label="t('snippets.edit.text')">
          <label class="check"><input type="radio" :checked="!macro" @change="setMacro(false)"> {{ t('macros.typeCommand') }}</label>
          <label class="check"><input type="radio" :checked="macro" @change="setMacro(true)"> {{ t('macros.typeMacro') }}</label>
        </div>
        <template v-if="macro">
          <MacroSteps v-model="form.steps" aria-describedby="snippet-vars" />
          <p class="hint">{{ t('macros.hint') }}</p>
        </template>
        <label v-else>{{ t('snippets.edit.text') }}<textarea v-model="form.text" class="field code" rows="6" spellcheck="false" autocomplete="off" aria-describedby="snippet-vars" /></label>
        <p id="snippet-vars" class="hint">{{ t('snippets.edit.varsHint', EXAMPLES) }}</p>
        <p v-if="looksLikeSecret(macro ? textOf(form) : form.text)" class="warn secret" role="status">{{ t('snippets.edit.secret', { example: SECRET_EXAMPLE }) }}</p>
        <label>{{ t('snippets.edit.tags') }}<input v-model="tagText" class="field" autocomplete="off"></label>
        <label v-if="!macro" class="check run"><input v-model="form.run" type="checkbox"> {{ t('snippets.edit.run') }}</label>
        <label class="check"><input v-model="form.confirm" type="checkbox"> {{ t('snippets.edit.confirm') }}</label>
        <label class="check"><input v-model="limited" type="checkbox"> {{ t('snippets.edit.limited') }}</label>
        <fieldset v-if="limited" class="where">
          <legend>{{ t('snippets.edit.where') }}</legend>
          <label v-for="g in groups" :key="g.id" class="check"><input type="checkbox" :checked="form.groups.includes(g.id)" @change="flip(form.groups, g.id)"> {{ t('snippets.edit.group', { name: g.name }) }}</label>
          <label v-for="s in servers" :key="s.id" class="check"><input type="checkbox" :checked="form.servers.includes(s.id)" @change="flip(form.servers, s.id)"> {{ s.name }}</label>
          <p v-if="lost" class="hint">{{ t('snippets.edit.lost', { n: lost }) }}</p>
        </fieldset>
        <p v-if="error" class="warn" role="alert">{{ error }}</p>
        <div class="buttons">
          <button v-if="form.id" type="button" class="btn del" :disabled="busy" @click="drop">{{ t('snippets.edit.delete') }}</button>
          <span class="gap" />
          <button type="submit" class="btn primary" :disabled="busy">{{ t('snippets.edit.save') }}</button>
        </div>
      </form>
      <p v-else class="hint">{{ t('snippets.edit.pick') }}</p>
    </div>
  </ModalPanel>
</template>

<style scoped>
.cols { display: grid; grid-template-columns: minmax(180px, 260px) minmax(0, 1fr); gap: 16px; min-height: 380px; }
.side { display: flex; flex-direction: column; gap: 8px; min-width: 0; }
.top { display: flex; gap: 6px; }
.top .field { flex: 1; min-width: 0; }
.list { flex: 1; min-height: 0; max-height: 60vh; margin: 0; padding: 0; overflow-y: auto; list-style: none; }
.row { display: flex; flex-direction: column; width: 100%; padding: 6px 8px; background: none; border: none; border-radius: var(--r-sm); color: var(--text); text-align: left; }
.row:hover, .row.on { background: var(--panel-2); }
.row.on { box-shadow: inset 0 0 0 1px var(--accent); }
.name, .tags { max-width: 100%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.tags { color: var(--muted); font-size: 11px; }
.form { display: flex; flex-direction: column; gap: 10px; min-width: 0; margin: 0; }
.form > label:not(.check) { display: grid; gap: 4px; color: var(--muted); font-size: 12px; }
.type { display: flex; gap: 16px; }
.check { display: flex; align-items: center; gap: 8px; font-size: 13px; }
.field { padding: 7px 10px; }
.code { resize: vertical; font-family: var(--mono, monospace); font-size: 12px; white-space: pre; }
.where { display: grid; gap: 4px; max-height: 170px; margin: 0; padding: 8px 10px; overflow-y: auto; border: 1px solid var(--line); border-radius: var(--r-md); }
legend { padding: 0 4px; color: var(--muted); font-size: 12px; }
.hint { margin: 0; color: var(--muted); font-size: 12px; }
.warn { margin: 0; padding: 7px 10px; background: var(--err-bg); border-radius: var(--r-sm); color: var(--err-fg); font-size: 13px; }
.buttons { display: flex; gap: 8px; }
.gap { flex: 1; }
</style>
