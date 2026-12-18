<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ROUTE_DIRECT, ROUTE_INHERIT, type RouteRow } from '../editorModel'

// Route reference of a server or a group: inherit, direct, or one of the routes.
defineProps<{ modelValue: string; routes: RouteRow[]; id: string; label: string }>()
defineEmits<{ 'update:modelValue': [value: string] }>()

const { t } = useI18n()
</script>

<template>
  <label :for="id">
    {{ label }}
    <select :id="id" class="field" :value="modelValue" @change="$emit('update:modelValue', ($event.target as HTMLSelectElement).value)">
      <option :value="ROUTE_INHERIT">{{ t('editor.route.inherit') }}</option>
      <option :value="ROUTE_DIRECT">{{ t('editor.route.direct') }}</option>
      <option v-for="r in routes" :key="r.key" :value="r.id">{{ r.name || t('editor.unnamed') }}</option>
    </select>
  </label>
</template>

<style scoped>
label { display: block; color: var(--muted); font-size: 12px; }
.field { display: block; margin-top: 4px; appearance: auto; }
</style>
