<script setup lang="ts">
// Breadcrumbs of the current remote folder that turn into a text field on click (or Ctrl+L).
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { breadcrumbs } from '../../models/sftpUtils'
import SftpIcon from './SftpIcon.vue'

const props = defineProps<{ path: string; ready: boolean }>()
const emit = defineEmits<{ navigate: [path: string]; done: [] }>()
const { t } = useI18n()

const crumbsEl = ref<HTMLElement>()
const pathInput = ref<HTMLInputElement>()
const crumbs = computed(() => breadcrumbs(props.path))
const editing = ref(false)
const text = ref('')

async function startEdit() {
  if (!props.ready) return
  text.value = props.path
  editing.value = true
  await nextTick()
  pathInput.value?.focus()
  pathInput.value?.select()
}

function cancel() {
  editing.value = false
}

function submit() {
  const value = text.value
  editing.value = false
  emit('done')
  emit('navigate', value)
}

function onCrumbsClick(e: MouseEvent) {
  if (!(e.target as HTMLElement).closest('button')) void startEdit()
}

// Keep the end of a long path in view.
watch(
  () => props.path,
  async () => {
    await nextTick()
    if (crumbsEl.value) crumbsEl.value.scrollLeft = crumbsEl.value.scrollWidth
  },
)

defineExpose({ startEdit })
</script>

<template>
  <div class="pathbar" :class="{ editing }">
    <input
      v-if="editing"
      ref="pathInput"
      v-model="text"
      class="field path-input"
      type="text"
      spellcheck="false"
      autocomplete="off"
      :aria-label="t('sftp.path.label')"
      @keydown.enter.prevent="submit"
      @keydown.esc.prevent.stop="cancel(); emit('done')"
      @blur="cancel"
    >
    <template v-else>
      <nav ref="crumbsEl" class="crumbs" :aria-label="t('sftp.path.breadcrumbs')" @click="onCrumbsClick">
        <ol>
          <li v-for="(c, i) in crumbs" :key="c.path">
            <button
              type="button"
              class="crumb"
              :class="{ current: i === crumbs.length - 1 }"
              :aria-current="i === crumbs.length - 1 ? 'page' : undefined"
              :title="c.path"
              @click="emit('navigate', c.path)"
            >{{ c.name }}</button>
          </li>
        </ol>
      </nav>
      <button type="button" class="ib small" :disabled="!ready" :title="t('sftp.path.edit')" :aria-label="t('sftp.path.edit')" @click="startEdit">
        <SftpIcon name="edit-path" :size="13" />
      </button>
    </template>
  </div>
</template>

<style scoped>
.pathbar {
  flex: 1;
  min-width: 0;
  height: 28px;
  margin-left: 4px;
  display: flex;
  align-items: center;
  background: var(--input-bg);
  border: 1px solid var(--line);
  border-radius: var(--r-sm);
}
.pathbar.editing { border-color: var(--accent); }
.path-input { height: 100%; padding: 0 8px; border: none; background: transparent; font: 12px var(--mono); }
.crumbs { flex: 1; min-width: 0; height: 100%; overflow-x: auto; scrollbar-width: none; cursor: text; }
.crumbs::-webkit-scrollbar { display: none; }
.crumbs ol { display: flex; align-items: center; height: 100%; margin: 0; padding: 0 4px; list-style: none; width: max-content; }
.crumbs li { display: flex; align-items: center; }
.crumbs li:nth-child(n + 3)::before { content: "/"; color: var(--muted); opacity: .6; font-size: 12px; }
.crumb { padding: 2px 5px; background: none; border: none; border-radius: 5px; color: var(--muted); font-size: 12px; white-space: nowrap; }
.crumb:hover { background: var(--panel-2); color: var(--text); }
.crumb.current { color: var(--text); font-weight: 600; }
</style>
