<template>
  <Multiselect
    v-model="selected"
    class="dsp-multiselect"
    :options="CATEGORY_OPTIONS"
    :multiple="true"
    :close-on-select="false"
    :hide-selected="true"
    :clear-on-select="false"
    :preserve-search="true"
    :show-labels="false"
    label="name"
    track-by="code"
    placeholder="Пусто — сохранится IAB25-3 · Порно"
  >
    <template #option="{ option }">
      <span class="font-mono text-[11px] text-white/45">{{ option.code }}</span>
      <span class="ml-2">{{ option.name }}</span>
    </template>
    <template #tag="{ option, remove }">
      <span class="multiselect__tag">
        <span class="font-mono text-[11px] opacity-80">{{ option.code }}</span>
        {{ option.name }}
        <i class="multiselect__tag-icon" tabindex="0" @mousedown.prevent="remove(option)" />
      </span>
    </template>
  </Multiselect>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import Multiselect from 'vue-multiselect'
import { CATEGORY_OPTIONS, type CategoryOption } from '@/catalog'

const props = defineProps<{ modelValue: string[] }>()
const emit = defineEmits<{ 'update:modelValue': [string[]] }>()

const selected = computed({
  get(): CategoryOption[] {
    return CATEGORY_OPTIONS.filter((item) => props.modelValue.includes(item.code))
  },
  set(value: CategoryOption[]) {
    emit(
      'update:modelValue',
      value.map((item) => item.code),
    )
  },
})
</script>
