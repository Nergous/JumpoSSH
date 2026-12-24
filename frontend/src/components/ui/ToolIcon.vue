<script setup lang="ts">
// More line icons (the base set is in AppIcon.vue): layout, favourites and file-manager buttons.
export type ToolIconName = 'star' | 'starFilled' | 'splitRight' | 'splitDown' | 'splitPick' | 'broadcast' | 'snippets' | 'tunnel' | 'route' | 'map' | 'files' | 'chevronDown' | 'chevronRight' | 'close' | 'download' | 'popOut' | 'popIn'

defineProps<{ name: ToolIconName; size?: number }>()

const PATHS: Record<ToolIconName, string[]> = {
  star: ['M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01z'],
  starFilled: ['M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01z'],
  splitRight: ['M3 4h18v16H3z', 'M12 4v16'],
  splitDown: ['M3 4h18v16H3z', 'M3 12h18'],
  broadcast: ['M12 13a1 1 0 1 0 0-2 1 1 0 0 0 0 2z', 'M8.5 8.5a5 5 0 0 0 0 7', 'M15.5 8.5a5 5 0 0 1 0 7', 'M5.6 5.6a9 9 0 0 0 0 12.8', 'M18.4 5.6a9 9 0 0 1 0 12.8'],
  snippets: ['m4 7 5 5-5 5', 'M12 17h8', 'M13 7h7', 'M13 12h7'],
  map: ['M4 14a2 2 0 1 0 0-4 2 2 0 0 0 0 4z', 'M20 7a2 2 0 1 0 0-4 2 2 0 0 0 0 4z', 'M20 14a2 2 0 1 0 0-4 2 2 0 0 0 0 4z', 'M20 21a2 2 0 1 0 0-4 2 2 0 0 0 0 4z', 'M6 12h12', 'M6 12c6 0 6-7 12-7', 'M6 12c6 0 6 7 12 7'],
  route: ['M5 21a2 2 0 1 0 0-4 2 2 0 0 0 0 4z', 'M19 7a2 2 0 1 0 0-4 2 2 0 0 0 0 4z', 'M7 19h9a3.5 3.5 0 0 0 0-7H8a3.5 3.5 0 0 1 0-7h9'],
  tunnel: ['M3 19v-6a9 9 0 0 1 18 0v6', 'M8 19v-6a4 4 0 0 1 8 0v6', 'M2 19h20'],
  splitPick: ['M3 4h18v16H3z', 'M11 4v16', 'M16 9.5v5', 'M13.5 12h5'],
  files: ['M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2Z', 'M12 11v5', 'M9.5 13.5 12 11l2.5 2.5'],
  chevronDown: ['M6 9l6 6 6-6'],
  chevronRight: ['M9 6l6 6-6 6'],
  close: ['M6 6l12 12', 'M18 6 6 18'],
  download: ['M12 3v12', 'M7 10l5 5 5-5', 'M5 21h14'],
  popOut: ['M14 4h6v6', 'M20 4l-9 9', 'M18 14v4a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h4'],
  popIn: ['M4 14v6h6', 'M4 20l9-9', 'M20 10V6a2 2 0 0 0-2-2H8a2 2 0 0 0-2 2v4'],
}
</script>

<template>
  <svg
    :width="size ?? 16"
    :height="size ?? 16"
    viewBox="0 0 24 24"
    :fill="name === 'starFilled' ? 'currentColor' : 'none'"
    stroke="currentColor"
    stroke-width="2"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <path v-for="d in PATHS[name]" :key="d" :d="d" />
  </svg>
</template>