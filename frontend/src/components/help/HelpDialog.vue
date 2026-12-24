<script setup lang="ts">
// The built-in help: a list of topics on the left, the selected topic on the right. The topics are
// plain data (i18n/help/) rendered as elements and text, never as HTML.
import { computed, nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useHotkeyBindings } from '../../composables/useHotkeyBindings'
import { DEFAULT_LANG, type Lang } from '../../i18n'
import { helpDocs } from '../../i18n/help'
import PacketGame from '../fun/PacketGame.vue'
import HelpInline from './HelpInline.vue'
import ModalPanel from '../ui/ModalPanel.vue'

const emit = defineEmits<{ close: [] }>()
const { t, locale } = useI18n()
const { rows } = useHotkeyBindings()

const sections = computed(() => helpDocs[locale.value as Lang] ?? helpDocs[DEFAULT_LANG])

const translated = computed(() => helpDocs[locale.value as Lang] !== undefined)

const currentId = ref(helpDocs[DEFAULT_LANG][0]!.id)
const section = computed(() => sections.value.find((s) => s.id === currentId.value) ?? sections.value[0]!)
const page = ref<HTMLElement>()
const nav = ref<HTMLElement>()

async function select(id: string, focus = false) {
  currentId.value = id
  await nextTick()
  if (page.value) page.value.scrollTop = 0
  if (focus) nav.value?.querySelector<HTMLElement>(`[data-topic="${id}"]`)?.focus()
}

/** Arrow keys, Home and End move between topics (selection follows focus, as in the ARIA tabs pattern). */
function onNavKey(e: KeyboardEvent) {
  const list = sections.value
  const i = list.findIndex((s) => s.id === currentId.value)
  const next =
    e.key === 'ArrowDown' || e.key === 'ArrowRight' ? (i + 1) % list.length
    : e.key === 'ArrowUp' || e.key === 'ArrowLeft' ? (i - 1 + list.length) % list.length
    : e.key === 'Home' ? 0
    : e.key === 'End' ? list.length - 1
    : -1
  if (next < 0) return
  e.preventDefault()
  void select(list[next]!.id, true)
}

// What packets do, typed anywhere in the help (by the keys, so any keyboard layout will do).
const WORD = ['KeyJ', 'KeyU', 'KeyM', 'KeyP']
const found = ref(false)
let typed = 0
function onType(e: KeyboardEvent) {
  if (found.value || e.ctrlKey || e.altKey || e.metaKey) return
  typed = e.code === WORD[typed] ? typed + 1 : e.code === WORD[0] ? 1 : 0
  if (typed < WORD.length) return
  typed = 0
  found.value = true
  if (page.value) page.value.scrollTop = 0
}
</script>

<template>
  <ModalPanel :title="t('help.title')" width="min(1020px, 96vw)" name="help" @close="emit('close')">
    <p v-if="!translated" class="untranslated">{{ t('help.untranslated') }}</p>
    <div class="help" :lang="translated ? undefined : DEFAULT_LANG" @keydown="onType">
      <nav class="nav" :aria-label="t('help.contents')">
        <div ref="nav" role="tablist" aria-orientation="vertical" :aria-label="t('help.contents')" @keydown="onNavKey">
          <button
            v-for="s in sections"
            :id="`help-tab-${s.id}`"
            :key="s.id"
            type="button"
            role="tab"
            class="topic"
            :class="{ on: s.id === section.id }"
            :data-topic="s.id"
            :aria-selected="s.id === section.id"
            aria-controls="help-page"
            :tabindex="s.id === section.id ? 0 : -1"
            @click="select(s.id)"
          >
            {{ s.title }}
          </button>
        </div>
      </nav>
      <div id="help-page" ref="page" class="page" role="tabpanel" tabindex="0" :aria-labelledby="`help-tab-${section.id}`">
        <PacketGame v-if="found" class="found" @close="((found = false), page?.focus())" />
        <h3>{{ section.title }}</h3>
        <template v-for="(block, i) in section.blocks" :key="`${section.id}-${i}`">
          <p v-if="block.type === 'p'"><HelpInline :text="block.text" /></p>
          <h4 v-else-if="block.type === 'h'">{{ block.text }}</h4>
          <ul v-else-if="block.type === 'ul'">
            <li v-for="(item, j) in block.items" :key="j"><HelpInline :text="item" /></li>
          </ul>
          <ol v-else-if="block.type === 'ol'">
            <li v-for="(item, j) in block.items" :key="j"><HelpInline :text="item" /></li>
          </ol>
          <p v-else-if="block.type === 'note'" class="note"><HelpInline :text="block.text" /></p>
          <table v-else-if="block.type === 'table'" class="grid">
            <thead>
              <tr><th v-for="(cell, j) in block.head" :key="j" scope="col"><HelpInline :text="cell" /></th></tr>
            </thead>
            <tbody>
              <tr v-for="(row, r) in block.rows" :key="r">
                <td v-for="(cell, j) in row" :key="j"><HelpInline :text="cell" /></td>
              </tr>
            </tbody>
          </table>
          <table v-else-if="block.type === 'hotkeys'" class="grid keys">
            <thead>
              <tr>
                <th scope="col">{{ t('help.hotkeyAction') }}</th>
                <th scope="col">{{ t('help.hotkeyCurrent') }}</th>
                <th scope="col">{{ t('help.hotkeyDefault') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in rows" :key="row.id" :data-action="row.id">
                <th scope="row">{{ t(row.label) }}</th>
                <td><kbd :class="{ changed: row.customized }">{{ row.keys || t('keys.none') }}</kbd></td>
                <td class="dim">{{ row.defaultKeys }}</td>
              </tr>
            </tbody>
          </table>
        </template>
      </div>
    </div>
    <template #footer>
      <span class="spacer" />
      <button type="button" class="btn primary" @click="emit('close')">{{ t('help.close') }}</button>
    </template>
  </ModalPanel>
</template>

<style scoped>
.found { margin-bottom: 16px; }
.untranslated { margin: 6px 0; color: var(--muted); font-size: 12px; }
.help { display: flex; gap: 16px; height: var(--modal-h, min(66vh, 640px)); margin-top: 6px; }
.nav { flex: none; width: 220px; overflow-y: auto; padding-right: 4px; border-right: 1px solid var(--line); }
.topic { display: block; width: 100%; padding: 7px 10px; background: none; border: none; border-radius: var(--r-sm); color: var(--muted); font-size: 13px; text-align: left; }
.topic:hover { background: var(--panel-2); color: var(--text); }
.topic.on { background: var(--panel-2); color: var(--accent); font-weight: 600; }
.page { flex: 1; min-width: 0; overflow-y: auto; padding: 0 6px 12px 0; font-size: 13px; line-height: 1.55; }
.page:focus-visible { outline-offset: -2px; }
h3 { margin: 4px 0 10px; font-size: 17px; }
h4 { margin: 16px 0 6px; font-size: 13px; font-weight: 600; }
p { margin: 8px 0; }
ul, ol { margin: 6px 0 10px; padding-left: 22px; }
li { margin: 4px 0; }
.note { padding: 8px 12px; background: var(--panel-2); border-left: 3px solid var(--accent); border-radius: var(--r-sm); }
.grid { width: 100%; margin: 8px 0 12px; border-collapse: collapse; font-size: 12px; }
.grid th, .grid td { padding: 5px 8px; border-bottom: 1px solid var(--line); text-align: left; vertical-align: top; }
.grid thead th { color: var(--muted); font-weight: 600; }
.keys tbody th { font-weight: 400; }
.keys td { white-space: nowrap; }
.dim { color: var(--muted); }
kbd { display: inline-block; padding: 0 6px; background: var(--panel-2); border: 1px solid var(--line); border-radius: 5px; font: 11px var(--mono); }
kbd.changed { border-color: var(--accent); color: var(--accent); }
.spacer { flex: 1; }
</style>
