<template>
  <Multiselect
    v-model="selected"
    class="dsp-multiselect"
    :options="options"
    :multiple="true"
    :close-on-select="false"
    :hide-selected="true"
    :clear-on-select="false"
    :preserve-search="true"
    :show-labels="false"
    :disabled="disabled || !options.length"
    label="name"
    track-by="id"
    :custom-label="targetOptionLabel"
    :placeholder="placeholder"
  >
    <template #option="{ option }">
      <span class="font-mono text-[11px] text-white/45">{{ targetOptionParts(option).code }}</span>
      <span class="ml-2">{{ targetOptionParts(option).name }}</span>
    </template>
    <template #tag="{ option, remove }">
      <span class="multiselect__tag">
        <span class="font-mono text-[11px] opacity-80">{{ targetOptionParts(option).code }}</span>
        {{ targetOptionParts(option).name }}
        <i class="multiselect__tag-icon" tabindex="0" @mousedown.prevent="remove(option)" />
      </span>
    </template>
  </Multiselect>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import Multiselect from 'vue-multiselect'
import { targetOptionLabel, targetOptionParts, type TargetOption } from '@/catalog'

const props = defineProps<{
  modelValue: number[]
  options: TargetOption[]
  disabled?: boolean
  placeholder?: string
}>()
const emit = defineEmits<{ 'update:modelValue': [number[]] }>()

const selected = computed({
  get(): TargetOption[] {
    const ids = props.modelValue || []
    return ids.map((id) => props.options.find((item) => item.id === id) || { id, name: String(id) })
  },
  set(value: TargetOption[]) {
    emit(
      'update:modelValue',
      value.map((item) => item.id),
    )
  },
})
</script>
