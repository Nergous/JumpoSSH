<script setup lang="ts">
// One row of the sidebar list: an avatar, a name and an optional second line. A saved server, the
// "Connect to ..." row and a recent address are all drawn by it.
//
// The option holds text only; what can be clicked next to it (the favourite star) goes into the
// `after` slot and is a sibling, so no interactive element sits inside an option.
defineProps<{
  label: string
  /** The second line (the address). */
  detail?: string
  title?: string
  /** The hue of a coloured avatar; without it the avatar is a neutral circle for an icon. */
  hue?: number
  /** The CSS colour the server is marked with: a bar at the start of the row. */
  mark?: string
}>()
const emit = defineEmits<{
  /** A click, Enter or Space; the event tells whether Shift was held. */
  activate: [e: MouseEvent | KeyboardEvent]
}>()
defineSlots<{
  /** What the avatar shows: initials or an icon. */
  avatar(): unknown
  /** Under the address: the route and the tags. */
  meta?(): unknown
  /** At the end of the option: a status icon. */
  badge?(): unknown
  /** Beside the option: a button. */
  after?(): unknown
}>()

/** Arrow keys move between the rows of the whole list (across groups); Enter and Space activate. */
function onKey(e: KeyboardEvent) {
  const row = e.currentTarget as HTMLElement
  if (e.key === 'Enter' || e.key === ' ') {
    e.preventDefault()
    emit('activate', e)
  } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp' || e.key === 'Home' || e.key === 'End') {
    e.preventDefault()
    const rows = [...(row.closest('[data-row-list]')?.querySelectorAll<HTMLElement>('[role="option"]') ?? [])]
    const i = rows.indexOf(row)
    const next = e.key === 'Home' ? rows[0] : e.key === 'End' ? rows[rows.length - 1] : rows[i + (e.key === 'ArrowDown' ? 1 : -1)]
    next?.focus()
  }
}
</script>

<template>
  <li class="server" role="presentation">
    <span v-if="mark" class="mark" :style="{ background: mark }" aria-hidden="true" />
    <div class="option" role="option" tabindex="0" :aria-selected="false" :title="title" @click="emit('activate', $event)" @keydown="onKey">
      <span v-if="hue !== undefined" class="avatar" :style="{ '--h': hue }" aria-hidden="true"><slot name="avatar" /></span>
      <span v-else class="avatar quick-avatar" aria-hidden="true"><slot name="avatar" /></span>
      <div class="info">
        <div class="name">{{ label }}</div>
        <div v-if="detail" class="addr">{{ detail }}</div>
        <slot name="meta" />
      </div>
      <slot name="badge" />
    </div>
    <slot name="after" />
  </li>
</template>

<style scoped>
/* No text selection: a server can be dragged onto a pane (useServerDrag). */
li.server { position: relative; display: flex; align-items: center; border-radius: var(--r-md); user-select: none; }
li.server:hover { background: var(--panel-2); }
.mark { position: absolute; left: 1px; top: 7px; bottom: 7px; width: 3px; border-radius: 2px; pointer-events: none; }
.option { flex: 1; min-width: 0; display: flex; align-items: center; gap: 10px; padding: 7px 34px 7px 10px; border-radius: var(--r-md); cursor: pointer; }
.option:focus-visible { outline-offset: -2px; }
.quick-avatar { background: var(--panel-2); border: 1px solid var(--line); color: var(--muted); }
li.server:hover .quick-avatar { background: var(--bg); }
.avatar {
  display: grid; place-items: center; flex: none; width: 32px; height: 32px; border-radius: 50%;
  background: hsl(var(--h) var(--av-s) var(--av-l)); color: var(--av-fg); font-size: 12px; font-weight: 600; letter-spacing: .02em;
}
.info { flex: 1; min-width: 0; }
.name { overflow: hidden; font-weight: 500; text-overflow: ellipsis; white-space: nowrap; }
.addr { overflow: hidden; color: var(--muted); font-size: 12px; text-overflow: ellipsis; white-space: nowrap; }
</style>
