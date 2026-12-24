<script setup lang="ts">
// A handful of confetti over a pane; it lets every click through and is removed by its parent.
const COLORS = ['--host-red', '--host-orange', '--host-yellow', '--host-green', '--host-teal', '--host-blue', '--host-purple', '--host-pink']
const pieces = Array.from({ length: 56 }, (_, i) => ({
  left: `${Math.random() * 100}%`,
  background: `var(${COLORS[i % COLORS.length]})`,
  animationDelay: `${Math.random() * 0.5}s`,
  '--drift': `${Math.random() * 120 - 60}px`,
  '--turn': `${Math.random() * 1080 - 540}deg`,
}))
</script>

<template>
  <div class="confetti" aria-hidden="true"><i v-for="(p, i) in pieces" :key="i" :style="p" /></div>
</template>

<style scoped>
.confetti { position: absolute; inset: 0; z-index: 2; overflow: hidden; pointer-events: none; }
i { position: absolute; top: -14px; width: 7px; height: 12px; border-radius: 2px; animation: fall 2s ease-in forwards; }
@keyframes fall { to { top: 105%; opacity: .4; transform: translateX(var(--drift)) rotate(var(--turn)); } }
@media (prefers-reduced-motion: reduce) { .confetti { display: none; } }
</style>
