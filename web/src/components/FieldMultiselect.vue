<template>
  <select v-if="!multiple" class="input" :value="single" @change="emit('update:modelValue', ($event.target as HTMLSelectElement).value)">
    <option value="">{{ placeholder || 'Выберите' }}</option>
    <option v-for="item in options" :key="item.value" :value="item.value">{{ item.title }}</option>
  </select>
  <select v-else class="input min-h-28" multiple :value="many" @change="onMany">
    <option v-for="item in options" :key="item.value" :value="item.value">{{ item.title }}</option>
  </select>
</template>

<script setup lang="ts">
import { computed } from 'vue'

export type Opt = { value: string; title: string }

const props = defineProps<{
  modelValue: string | string[]
  options: Opt[]
  multiple?: boolean
  allowEmpty?: boolean
  placeholder?: string
}>()
const emit = defineEmits<{ 'update:modelValue': [string | string[]] }>()

const single = computed(() => (Array.isArray(props.modelValue) ? '' : props.modelValue || ''))
const many = computed(() => (Array.isArray(props.modelValue) ? props.modelValue : []))

function onMany(event: Event) {
  const selected = [...(event.target as HTMLSelectElement).selectedOptions].map((item) => item.value)
  emit('update:modelValue', selected)
}
</script>
