<script setup lang="ts">
// Context menu of the file list: arrow keys move, Enter runs, Escape/Tab/outside click close.
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import SftpIcon, { type SftpIconName } from './SftpIcon.vue'

export interface MenuItem {
  id: string
  icon: SftpIconName
  label: string
  danger?: boolean
  run: () => void
}

const props = defineProps<{ items: MenuItem[]; x: number; y: number }>()
const emit = defineEmits<{ close: [refocus: boolean]; run: [item: MenuItem] }>()
const { t } = useI18n()

const el = ref<HTMLElement>()
const pos = ref({ x: props.x, y: props.y })

function buttons(): HTMLElement[] {
  return [...(el.value?.querySelectorAll<HTMLElement>('button') ?? [])]
}

function onKey(e: KeyboardEvent) {
  const list = buttons()
  const i = list.indexOf(document.activeElement as HTMLElement)
  if (e.key === 'ArrowDown') list[(i + 1) % list.length]?.focus()
  else if (e.key === 'ArrowUp') list[(i - 1 + list.length) % list.length]?.focus()
  else if (e.key === 'Home') list[0]?.focus()
  else if (e.key === 'End') list[list.length - 1]?.focus()
  else if (e.key === 'Escape' || e.key === 'Tab') emit('close', true)
  else return
  e.preventDefault()
  e.stopPropagation()
}

function onOutsideDown(e: Event) {
  if (!el.value?.contains(e.target as Node)) emit('close', false)
}

const onWindowBlur = () => emit('close', false)

onMounted(async () => {
  document.addEventListener('mousedown', onOutsideDown, true)
  window.addEventListener('blur', onWindowBlur)
  await nextTick()
  // Keep the menu inside its positioned container.
  const box = el.value?.offsetParent?.getBoundingClientRect()
  if (el.value && box) {
    pos.value = {
      x: Math.max(4, Math.min(props.x, box.width - el.value.offsetWidth - 4)),
      y: Math.max(4, Math.min(props.y, box.height - el.value.offsetHeight - 4)),
    }
  }
  buttons()[0]?.focus()
})

onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onOutsideDown, true)
  window.removeEventListener('blur', onWindowBlur)
})
</script>

<template>
  <ul ref="el" class="menu" role="menu" :aria-label="t('sftp.menu.label')" :style="{ left: `${pos.x}px`, top: `${pos.y}px` }" @keydown="onKey" @contextmenu.prevent>
    <li v-for="item in items" :key="item.id" role="none">
      <button type="button" role="menuitem" class="mi" :class="{ danger: item.danger }" @click="emit('run', item)">
        <SftpIcon :name="item.icon" :size="14" />
        <span>{{ item.label }}</span>
      </button>
    </li>
  </ul>
</template>

<style scoped>
.menu {
  animation: pop-in .12s var(--ease-out); transform-origin: top left;
  position: absolute;
  z-index: 3;
  min-width: 180px;
  margin: 0;
  padding: 4px;
  list-style: none;
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: var(--r-md);
  box-shadow: var(--shadow);
}
.mi { display: flex; align-items: center; gap: 8px; width: 100%; padding: 6px 10px; background: none; border: none; border-radius: var(--r-sm); text-align: left; }
.mi:hover, .mi:focus-visible { background: var(--panel-2); }
.mi:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
.mi.danger { color: var(--err); }
</style>
