<script setup lang="ts">
// The game: Space or a click jumps. It pauses when it loses the focus, when it is not visible and when the
// connection is back. The focus stays here then: somebody who is hitting the space bar must not suddenly
// type into a shell.
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { readText, writeText } from '../../lib/storage'
import { jump, newGame, score, step, WORLD } from '../../models/packetGame'

const props = withDefaults(defineProps<{ /** The connection is back. */ connected?: boolean; visible?: boolean }>(), { connected: false, visible: true })
const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()

const BEST_KEY = 'jumpossh.gameBest'
const root = ref<HTMLElement>()
const canvas = ref<HTMLCanvasElement>()
let game = newGame()
let frame = 0
let last = 0
const running = ref(false)
const over = ref(false)
const points = ref(0)
const best = ref(Math.max(0, Number(readText(BEST_KEY)) || 0))
const message = computed(() =>
  props.connected ? t('fun.back')
  : over.value ? t('fun.over', { points: points.value })
  : running.value ? ''
  : t('fun.start'),
)

function draw() {
  const c = canvas.value
  const ctx = c?.getContext('2d')
  if (!c || !ctx) return
  const css = getComputedStyle(c)
  const color = (name: string) => css.getPropertyValue(name).trim() || '#888'
  const k = c.width / WORLD.width
  const ground = WORLD.height - 16
  ctx.setTransform(k, 0, 0, k, 0, 0)
  ctx.clearRect(0, 0, WORLD.width, WORLD.height)
  ctx.fillStyle = color('--line')
  ctx.fillRect(0, ground, WORLD.width, 2)
  ctx.fillStyle = color('--err')
  for (const w of game.walls) ctx.fillRect(w.x, ground - w.h, w.w, w.h)
  ctx.fillStyle = color('--accent')
  ctx.fillRect(WORLD.playerX, ground - game.y - WORLD.playerSize, WORLD.playerSize, WORLD.playerSize)
}

function tick(now: number) {
  if (!running.value) return
  step(game, (now - last) / 1000)
  last = now
  points.value = score(game)
  draw()
  if (game.over) {
    running.value = false
    over.value = true
    if (points.value > best.value) {
      best.value = points.value
      writeText(BEST_KEY, String(best.value))
    }
    return
  }
  frame = requestAnimationFrame(tick)
}

function pause() {
  running.value = false
  cancelAnimationFrame(frame)
}

/** Space, a click: starts, goes on or jumps. */
function act() {
  if (props.connected) return
  if (!running.value) {
    if (over.value) game = newGame()
    over.value = false
    running.value = true
    last = performance.now()
    frame = requestAnimationFrame(tick)
  }
  jump(game)
}

function onKey(e: KeyboardEvent) {
  if (e.key === 'Tab') return
  if (e.key === 'Escape') emit('close')
  else if ((e.target as HTMLElement).closest('button')) return
  else if (e.code === 'Space' || e.code === 'ArrowUp') {
    if (!e.repeat) act()
  } else if (e.code === 'KeyP') pause()
  else return
  e.preventDefault()
  e.stopPropagation()
}

watch(() => props.connected || !props.visible, (stop) => stop && pause())
onMounted(() => {
  draw()
  root.value?.focus()
})
onBeforeUnmount(pause)
</script>

<template>
  <div ref="root" class="game" role="group" tabindex="0" :aria-label="t('fun.label')" @keydown="onKey" @blur="pause">
    <div class="top">
      <span>{{ t('fun.points', { points, best }) }}</span>
      <button type="button" class="btn small" @click="emit('close')">{{ connected ? t('fun.toTerminal') : t('fun.close') }}</button>
    </div>
    <div class="field-wrap" @pointerdown.prevent="(root?.focus(), act())">
      <canvas ref="canvas" :width="WORLD.width * 2" :height="WORLD.height * 2" aria-hidden="true" />
      <p v-if="message" role="status">{{ message }}</p>
    </div>
  </div>
</template>

<style scoped>
.game { display: grid; gap: 6px; width: min(480px, 100%); padding: 8px 10px; background: var(--panel); border: 1px solid var(--line); border-radius: var(--r-md); box-shadow: var(--shadow); font-size: 12px; }
.game:focus { border-color: var(--accent); }
.top { display: flex; align-items: center; justify-content: space-between; gap: 8px; font-variant-numeric: tabular-nums; }
.small { padding: 3px 10px; font-size: 12px; }
.field-wrap { position: relative; cursor: pointer; }
canvas { display: block; width: 100%; background: var(--bg); border-radius: var(--r-sm); }
p { position: absolute; inset: 0 12px auto; margin: 14px 0 0; color: var(--text); text-align: center; pointer-events: none; }
</style>
