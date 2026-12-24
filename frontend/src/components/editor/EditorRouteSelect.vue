<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ROUTE_DIRECT, ROUTE_INHERIT, type RouteRow } from '../../models/editorModel'
import SelectBox from '../ui/SelectBox.vue'

// Route reference of a server or a group: inherit, direct, or one of the routes.
const props = defineProps<{ modelValue: string; routes: RouteRow[]; id: string; label: string }>()
defineEmits<{ 'update:modelValue': [value: string] }>()

const { t } = useI18n()
const options = computed(() => [
  { value: ROUTE_INHERIT, label: t('editor.route.inherit') },
  { value: ROUTE_DIRECT, label: t('editor.route.direct') },
  ...props.routes.map((r) => ({ value: r.id, label: r.name || t('editor.unnamed') })),
])
</script>

<template>
  <div>
    <label :for="id">{{ label }}</label>
    <SelectBox :id="id" :model-value="modelValue" :options="options" @update:model-value="$emit('update:modelValue', $event)" />
  </div>
</template>

<style scoped>
label { display: block; color: var(--muted); font-size: 12px; }
</style>