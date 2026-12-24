<script setup lang="ts">
// Asked when text with line breaks is pasted while input is broadcast: every line would run in several
// servers at once. The safe answers come first; the focus starts on "Cancel".
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useBroadcast, type PasteQuestion } from '../../composables/useBroadcast'
import { unwrapPaste } from '../../models/broadcastModel'
import ModalPanel from '../ui/ModalPanel.vue'

const props = defineProps<{ question: PasteQuestion }>()
const { t } = useI18n()
const { answerPaste } = useBroadcast()

const cancelButton = ref<HTMLButtonElement>()
/** The pasted text as lines, without control characters: what is shown is what the eye can check. */
const preview = computed(() =>
  unwrapPaste(props.question.data).text.replace(/\r\n?|\n/g, '\n').replace(/[\x00-\x08\x0b-\x1f\x7f]/g, '\uFFFD').replace(/\n+$/, ''),
)

onMounted(() => cancelButton.value?.focus())
</script>

<template>
  <ModalPanel :title="t('broadcast.paste.title', { n: question.panes })" width="min(520px, 94vw)" :resizable="false" alert :level="12" @close="answerPaste('cancel')">
    <p class="text">{{ question.lines > 1 ? t('broadcast.paste.text', { lines: question.lines }) : t('broadcast.paste.one') }}</p>
    <pre class="preview" tabindex="0" :aria-label="t('broadcast.paste.preview')">{{ preview }}</pre>
    <template #footer>
      <button ref="cancelButton" type="button" class="btn" @click="answerPaste('cancel')">{{ t('prompt.cancel') }}</button>
      <button type="button" class="btn" @click="answerPaste('here')">{{ t('broadcast.paste.here') }}</button>
      <button type="button" class="btn primary destructive" @click="answerPaste('all')">{{ t('broadcast.paste.all', { n: question.panes }) }}</button>
    </template>
  </ModalPanel>
</template>

<style scoped>
.text { margin: 4px 0 10px; color: var(--muted); }
.preview { max-height: 220px; margin: 0; padding: 8px 10px; overflow: auto; background: var(--term-bg); border: 1px solid var(--line); border-radius: var(--r-md); color: var(--text); font-family: var(--mono, monospace); font-size: 12px; white-space: pre; }
.btn.destructive { background: var(--err); border-color: var(--err); color: var(--danger-fg); }
</style>