<script setup lang="ts">
// The load of a connected server in its sidebar row: a CPU line and bars for memory and the fullest disk.
// A click opens the details.
import { computed, nextTick, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { diskPercent, fullestDisk, level, memPercent, sparkline, uptimeParts, type ServerLoad } from '../../models/monitorModel'
import { formatSize } from '../../models/sftpUtils'

const props = defineProps<{ load: ServerLoad; name: string }>()
const { t } = useI18n()

const button = ref<HTMLButtonElement>()
const card = ref<HTMLElement>()
const open = ref(false)
const place = ref({ left: '0px', top: '0px' })

const pct = (p: number | null) => (p === null ? '…' : `${Math.round(p)}%`)
const s = computed(() => props.load.sample)
const mem = computed(() => memPercent(s.value))
const disk = computed(() => fullestDisk(s.value))
const diskPct = computed(() => (disk.value ? diskPercent(disk.value) : null))
const cpuLine = (w: number, h: number) => sparkline(props.load.history.map((p) => p.cpu), w, h)
const memLine = (w: number, h: number) => sparkline(props.load.history.map((p) => p.mem), w, h)
const summary = computed(() => {
  const figures = { cpu: pct(s.value.cpu), mem: pct(mem.value), disk: pct(diskPct.value) }
  return disk.value ? t('monitor.summary', figures) : t('monitor.summaryNoDisk', figures)
})
const uptime = computed(() => {
  const u = uptimeParts(s.value.uptime)
  return u.d > 0 ? t('monitor.uptimeDays', u) : u.h > 0 ? t('monitor.uptimeHours', u) : t('monitor.uptimeMinutes', u)
})
const ofTotal = (used: number, total: number) => t('monitor.ofTotal', { used: formatSize(used), total: formatSize(total) })

function close(refocus = false) {
  if (!open.value) return
  open.value = false
  document.removeEventListener('mousedown', onOutside, true)
  document.removeEventListener('scroll', onOutside, true)
  window.removeEventListener('resize', onResize)
  if (refocus) button.value?.focus()
}
const onResize = () => close()
/** A click elsewhere, or the list scrolls away from under the card. */
function onOutside(e: Event) {
  const at = e.target as Node
  if (!card.value?.contains(at) && !button.value?.contains(at)) close()
}

async function toggle() {
  if (open.value) return close()
  open.value = true
  document.addEventListener('mousedown', onOutside, true)
  document.addEventListener('scroll', onOutside, true)
  window.addEventListener('resize', onResize)
  await nextTick()
  const r = button.value!.getBoundingClientRect()
  const box = card.value!
  const left = Math.max(8, Math.min(r.right + 8, window.innerWidth - box.offsetWidth - 8))
  const top = Math.max(8, Math.min(r.top - 12, window.innerHeight - box.offsetHeight - 8))
  place.value = { left: `${left}px`, top: `${top}px` }
  box.focus()
}
onBeforeUnmount(() => close())
</script>

<template>
  <button ref="button" type="button" class="load" :title="summary" :aria-label="t('monitor.button', { name, summary })" aria-haspopup="dialog" :aria-expanded="open" @click="toggle">
    <svg width="46" height="12" viewBox="0 0 46 12" aria-hidden="true"><polyline :points="cpuLine(46, 11)" /></svg>
    <span class="bar" :class="level(mem)"><i :style="{ width: `${mem}%` }" /></span>
    <span v-if="diskPct !== null" class="bar" :class="level(diskPct)"><i :style="{ width: `${diskPct}%` }" /></span>
  </button>
  <Teleport to="body">
    <Transition name="load-card">
      <div v-if="open" ref="card" class="load-card" role="dialog" tabindex="-1" :aria-label="t('monitor.of', { name })" :style="place" @keydown.esc.stop.prevent="close(true)">
        <h3>{{ name }}</h3>
        <section>
          <div class="line"><span>{{ t('monitor.cpu') }}</span><b>{{ pct(s.cpu) }}</b></div>
          <svg class="chart" viewBox="0 0 240 36" preserveAspectRatio="none" aria-hidden="true"><polyline :points="cpuLine(240, 35)" /></svg>
          <div class="sub">{{ t('monitor.cores', { n: s.cores }) }} · {{ t('monitor.loadAverage', { list: s.load.map((x) => x.toFixed(2)).join(' ') }) }}</div>
        </section>
        <section>
          <div class="line"><span>{{ t('monitor.memory') }}</span><b>{{ pct(mem) }}</b></div>
          <svg class="chart" viewBox="0 0 240 36" preserveAspectRatio="none" aria-hidden="true"><polyline :points="memLine(240, 35)" /></svg>
          <div class="sub">{{ ofTotal(s.memUsed, s.memTotal) }}<template v-if="s.swapTotal"> · {{ t('monitor.swap') }} {{ ofTotal(s.swapUsed, s.swapTotal) }}</template></div>
        </section>
        <section v-if="s.disks.length">
          <div class="line"><span>{{ t('monitor.disks') }}</span></div>
          <div v-for="d in s.disks" :key="d.mount" class="disk">
            <div class="line"><span class="mount" :title="d.mount">{{ d.mount }}</span><b>{{ pct(diskPercent(d)) }}</b></div>
            <span class="bar" :class="level(diskPercent(d))"><i :style="{ width: `${diskPercent(d)}%` }" /></span>
            <div class="sub">{{ t('monitor.free', { size: formatSize(d.avail) }) }}</div>
          </div>
        </section>
        <div class="sub">{{ uptime }}</div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
/* The row keeps room for the star on its right; the button sits between the text and the star. */
.load { flex: none; display: grid; gap: 2px; width: 54px; margin: 0 32px 0 -28px; padding: 4px; background: none; border: none; border-radius: var(--r-sm); }
.load:hover { background: var(--bg); }
svg { display: block; overflow: visible; }
polyline { fill: none; stroke: var(--accent); stroke-width: 1.2; stroke-linejoin: round; vector-effect: non-scaling-stroke; }
.bar { display: block; height: 3px; overflow: hidden; background: var(--line); border-radius: 2px; }
.bar i { display: block; height: 100%; background: var(--ok); }
.bar.high i { background: var(--warn); }
.bar.full i { background: var(--err); }
.load-card {
  position: fixed; z-index: 60; display: grid; gap: 12px; width: 272px; max-height: calc(100vh - 16px); padding: 12px 14px; overflow-y: auto;
  background: var(--panel); border: 1px solid var(--line); border-radius: var(--r-lg); box-shadow: var(--shadow); font-size: 13px;
}
.load-card:focus { outline: none; }
/* It comes out of the button on its left and goes back there. */
.load-card-enter-active { transform-origin: top left; transition: opacity .16s ease, transform .2s var(--ease-out); }
.load-card-leave-active { transform-origin: top left; transition: opacity .14s ease, transform .14s ease; pointer-events: none; }
.load-card-enter-from, .load-card-leave-to { opacity: 0; transform: translateX(-8px) scale(.97); }
h3 { margin: 0; overflow: hidden; font-size: 14px; text-overflow: ellipsis; white-space: nowrap; }
.line { display: flex; justify-content: space-between; gap: 12px; }
.chart { width: 100%; height: 36px; margin: 4px 0; border-bottom: 1px solid var(--line); }
.sub { color: var(--muted); font-size: 12px; }
.disk { margin-top: 6px; }
.disk .bar { height: 5px; margin: 3px 0; }
.mount { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
</style>
