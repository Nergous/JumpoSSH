<script setup lang="ts">
// Before a saved command goes to the terminals: values of its variables, the panes that get it, the text as
// it will be typed and what to be careful about.
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useIdentity } from '../../composables/useIdentity'
import { useServers } from '../../composables/useServers'
import { marksPastes, useSnippets, type SendRequest } from '../../composables/useSnippets'
import { badValue, isSecretName, looksDestructive, runsAnyway, textOf, variablesOf, type Values } from '../../models/snippetModel'
import ModalPanel from '../ui/ModalPanel.vue'

const props = defineProps<{ request: SendRequest }>()
const { t } = useI18n()
const { livePanes, remembered, send, cancel, textFor, stepsFor } = useSnippets()
const { identity, productionOf } = useIdentity()
const { groups } = useServers()

const snippet = computed(() => props.request.snippet)
const names = variablesOf(textOf(props.request.snippet))
const values = reactive<Values>(Object.fromEntries(names.map((n) => [n, isSecretName(n) ? '' : (remembered.get(n) ?? '')])))
const chosen = reactive(new Set(props.request.panes.map((p) => p.key)))

/** The chosen panes that still have a connection. */
const targets = computed(() => livePanes.value.filter((p) => chosen.has(p.key)))
/** Groups with at least two open panes: they can be chosen in one go. */
const openGroups = computed(() =>
  groups.value
    .map((g) => ({ id: g.id, name: g.name, keys: livePanes.value.filter((p) => p.server.group === g.id).map((p) => p.key) }))
    .filter((g) => g.keys.length > 1),
)
function choose(keys: string[]) {
  chosen.clear()
  for (const k of keys) chosen.add(k)
}
function flip(key: string) {
  if (!chosen.delete(key)) chosen.add(key)
}

const macro = computed(() => snippet.value.steps.length > 0)
/** What a pane gets, as text to read: the text itself or the steps of a macro in words. */
function describe(pane: SendRequest['panes'][number], shown: Values): string {
  if (!macro.value) return textFor(snippet.value, pane, shown)
  return stepsFor(snippet.value, pane, shown)
    .map((x) => t(`macros.show.${x.kind === 'send' && x.run ? 'enter' : x.kind}`, { text: x.text, seconds: x.seconds }))
    .join('\n')
}

const ready = computed(() => targets.value.length > 0 && names.every((n) => !badValue(values[n] ?? '')))
/** What is typed, by pane; secrets as dots, missing values as their names. Equal texts are shown once. */
const previews = computed(() => {
  const shown: Values = {}
  for (const n of names) if (values[n]) shown[n] = isSecretName(n) ? '••••••' : values[n]
  const by = new Map<string, string[]>()
  for (const p of targets.value) {
    const text = describe(p, shown)
    by.set(text, [...(by.get(text) ?? []), p.server.name])
  }
  return [...by].map(([text, servers]) => ({ text, servers: servers.join(', ') }))
})

const production = computed(() => productionOf(targets.value.map((p) => p.server)).map((s) => s.name).join(', '))
const destructive = computed(() => targets.value.some((p) => looksDestructive(textFor(snippet.value, p, values))))
/** Panes where "only paste" would run every line but the last. */
const cannotPaste = computed(() => targets.value.some((p) => runsAnyway(snippet.value.text, false, marksPastes(p))))
const risky = computed(() => destructive.value || production.value !== '' || targets.value.length > 1)

const body = ref<HTMLElement>()
const cancelButton = ref<HTMLButtonElement>()
const fields = () => [...(body.value?.querySelectorAll<HTMLInputElement>('.vars input') ?? [])]
onMounted(async () => {
  await nextTick()
  // The first value to fill in; with nothing to fill in, the answer that does no harm.
  const field = fields()[0]
  if (field) {
    field.focus()
    field.select()
  } else cancelButton.value?.focus()
})

function go(run: boolean) {
  if (ready.value && (run || !cannotPaste.value)) send(snippet.value, targets.value, { ...values }, run)
}
/** Enter in a value: the next empty one, or what the snippet was saved to do; past a warning only with a button. */
function onEnter(e: KeyboardEvent) {
  if (e.isComposing) return
  const next = fields().find((el) => el.value === '')
  if (next) next.focus()
  else if (risky.value || snippet.value.confirm || (!macro.value && !snippet.value.run && cannotPaste.value)) cancelButton.value?.focus()
  else go(snippet.value.run)
}
</script>

<template>
  <ModalPanel :title="snippet.name" width="min(600px, 94vw)" name="snippet-send" alert :level="12" @close="cancel">
    <div ref="body">
      <div v-if="names.length" class="vars">
        <label v-for="n in names" :key="n">
          <span>{{ n }}</span>
          <input v-model="values[n]" class="field" :type="isSecretName(n) ? 'password' : 'text'" autocomplete="off" spellcheck="false" @keydown.enter.prevent="onEnter">
        </label>
      </div>

      <fieldset v-if="livePanes.length > 1" class="panes">
        <legend>{{ t('snippets.send.where') }}</legend>
        <div class="quick">
          <button type="button" class="btn small" @click="choose(livePanes.map((p) => p.key))">{{ t('snippets.send.all') }}</button>
          <button v-for="g in openGroups" :key="g.id" type="button" class="btn small" @click="choose(g.keys)">{{ t('snippets.send.group', { name: g.name, n: g.keys.length }) }}</button>
        </div>
        <label v-for="p in livePanes" :key="p.key" class="pane">
          <input type="checkbox" :checked="chosen.has(p.key)" @change="flip(p.key)">
          <span class="name">{{ p.server.name }}</span>
          <span v-if="identity(p.server).production" class="prod-chip">{{ t('identity.prodChip') }}</span>
        </label>
      </fieldset>

      <p v-if="targets.length === 0" class="warn" role="alert">{{ t('snippets.send.nobody') }}</p>
      <div v-for="p in previews" :key="p.text">
        <h4>{{ previews.length > 1 ? p.servers : t('snippets.send.preview') }}</h4>
        <pre class="preview" tabindex="0">{{ p.text }}</pre>
      </div>

      <div role="status">
        <p v-if="destructive" class="warn">{{ t('snippets.send.destructive') }}</p>
        <p v-if="production" class="warn">{{ t('snippets.send.production', { names: production }) }}</p>
        <p v-if="cannotPaste" class="warn">{{ t('snippets.send.cannotPaste') }}</p>
      </div>
    </div>
    <template #footer>
      <button ref="cancelButton" type="button" class="btn" @click="cancel">{{ t('prompt.cancel') }}</button>
      <button v-if="!macro" type="button" class="btn" :class="{ primary: !snippet.run }" :disabled="!ready || cannotPaste" @click="go(false)">{{ t('snippets.send.paste') }}</button>
      <button type="button" class="btn" :class="{ primary: snippet.run || macro, destructive: risky }" :disabled="!ready" @click="go(true)">
        {{ targets.length > 1 ? t('snippets.send.runMany', { n: targets.length }) : t('snippets.send.run') }}
      </button>
    </template>
  </ModalPanel>
</template>

<style scoped>
.vars { display: grid; gap: 8px; margin: 4px 0 12px; }
.vars label { display: grid; grid-template-columns: minmax(80px, 30%) 1fr; align-items: center; gap: 10px; }
.vars span { overflow: hidden; text-overflow: ellipsis; font-family: var(--mono, monospace); font-size: 12px; }
.panes { display: grid; gap: 4px; max-height: 200px; margin: 0 0 12px; padding: 8px 10px; overflow-y: auto; border: 1px solid var(--line); border-radius: var(--r-md); }
legend { padding: 0 4px; color: var(--muted); font-size: 12px; }
.quick { display: flex; flex-wrap: wrap; gap: 6px; margin-bottom: 4px; }
.pane { display: flex; align-items: center; gap: 8px; }
.pane .name { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
h4 { margin: 0 0 4px; color: var(--muted); font-size: 12px; font-weight: 500; }
.preview { max-height: 180px; margin: 0 0 10px; padding: 8px 10px; overflow: auto; background: var(--term-bg); border: 1px solid var(--line); border-radius: var(--r-md); color: var(--text); font-family: var(--mono, monospace); font-size: 12px; white-space: pre; }
.warn { margin: 0 0 8px; padding: 7px 10px; background: var(--err-bg); border-radius: var(--r-sm); color: var(--err-fg); font-size: 13px; }
.btn.small { padding: 2px 10px; font-size: 12px; }
.btn.destructive { background: var(--err); border-color: var(--err); color: var(--danger-fg); }
.btn:disabled { opacity: .45; }
</style>
