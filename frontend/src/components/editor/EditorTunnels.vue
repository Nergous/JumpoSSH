<script setup lang="ts">
// The "Tunnels" part of a server in the editor: one card per forwarded port.
import { nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { isExposed, MAX_TUNNELS, TUNNEL_TYPES, tunnelIssues, tunnelRow, type TunnelField, type TunnelRow } from '../../models/tunnelModel'
import type { TunnelType } from '../../types'
import SelectBox from '../ui/SelectBox.vue'

const props = defineProps<{ rows: TunnelRow[] }>()
const { t } = useI18n()
const root = ref<HTMLElement>()

const typeOptions = () => TUNNEL_TYPES.map((x) => ({ value: x, label: t(`tunnels.type.${x}`) }))
const bad = (r: TunnelRow, f: TunnelField) => tunnelIssues(r).includes(f)

async function add() {
  props.rows.push(tunnelRow())
  await nextTick()
  const cards = root.value?.querySelectorAll<HTMLElement>('.card')
  cards?.[cards.length - 1]?.querySelector<HTMLInputElement>('input.port')?.focus()
}
</script>

<template>
  <div ref="root" class="tunnels">
    <p class="hint">{{ t('tunnels.intro') }}</p>
    <fieldset v-for="(r, i) in rows" :key="r.key" class="card">
      <legend class="sr-only">{{ t('tunnels.nth', { n: i + 1 }) }}</legend>
      <div class="head">
        <SelectBox :model-value="r.type" :options="typeOptions()" :aria-label="t('tunnels.typeLabel')" @update:model-value="r.type = $event as TunnelType" />
        <input v-model="r.name" class="field" :placeholder="t('tunnels.name')" :aria-label="t('tunnels.name')" maxlength="100" autocomplete="off">
        <button type="button" class="ib" :title="t('tunnels.remove')" :aria-label="t('tunnels.remove')" @click="rows.splice(i, 1)">×</button>
      </div>
      <p class="hint">{{ t(`tunnels.explain.${r.type}`) }}</p>
      <div class="ends">
        <div>
          <span class="lbl">{{ r.type === 'remote' ? t('tunnels.listenThere') : t('tunnels.listenHere') }}</span>
          <div class="addr">
            <input v-model="r.bindHost" class="field" placeholder="127.0.0.1" :aria-label="t('tunnels.address')" :aria-invalid="bad(r, 'bindHost')" autocomplete="off" spellcheck="false">
            <input v-model="r.bindPort" class="field port" inputmode="numeric" :placeholder="r.type === 'dynamic' ? '1080' : '8080'" :aria-label="t('tunnels.port')" :aria-invalid="bad(r, 'bindPort')" autocomplete="off">
          </div>
        </div>
        <div v-if="r.type !== 'dynamic'">
          <span class="lbl">{{ r.type === 'remote' ? t('tunnels.targetHere') : t('tunnels.targetThere') }}</span>
          <div class="addr">
            <input v-model="r.host" class="field" placeholder="localhost" :aria-label="t('tunnels.address')" :aria-invalid="bad(r, 'host')" autocomplete="off" spellcheck="false">
            <input v-model="r.port" class="field port" inputmode="numeric" placeholder="80" :aria-label="t('tunnels.port')" :aria-invalid="bad(r, 'port')" autocomplete="off">
          </div>
        </div>
      </div>
      <p v-if="isExposed(r.bindHost)" class="warn" role="status">{{ r.type === 'remote' ? t('tunnels.exposedRemote') : t('tunnels.exposed') }}</p>
      <label class="check"><input v-model="r.auto" type="checkbox"> {{ t('tunnels.auto') }}</label>
    </fieldset>
    <button type="button" class="btn" :disabled="rows.length >= MAX_TUNNELS" @click="add">{{ t('tunnels.add') }}</button>
  </div>
</template>

<style scoped>
.tunnels { display: grid; justify-items: start; gap: 12px; }
.card { display: grid; gap: 8px; width: 100%; min-width: 0; margin: 0; padding: 10px 12px; border: 1px solid var(--line); border-radius: var(--r-md); }
.head { display: grid; grid-template-columns: minmax(150px, 220px) minmax(0, 1fr) auto; align-items: center; gap: 8px; }
.ends { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 12px; }
.lbl { display: block; margin-bottom: 4px; color: var(--muted); font-size: 12px; }
.addr { display: grid; grid-template-columns: minmax(0, 1fr) 80px; gap: 6px; }
.field { padding: 7px 10px; }
.field[aria-invalid="true"] { border-color: var(--err); }
.hint { margin: 0; color: var(--muted); font-size: 12px; }
.warn { margin: 0; padding: 6px 10px; background: var(--err-bg); border-radius: var(--r-sm); color: var(--err-fg); font-size: 12px; }
.check { display: flex; align-items: center; gap: 8px; font-size: 13px; }
</style>
