<template>
  <Multiselect
    :model-value="selected"
    class="dsp-multiselect"
    :options="options"
    :multiple="multiple"
    :close-on-select="!multiple"
    :hide-selected="multiple"
    :clear-on-select="false"
    :allow-empty="allowEmpty"
    :disabled="disabled"
    :searchable="searchable"
    :show-labels="false"
    :placeholder="placeholder"
    label="title"
    track-by="value"
    @update:model-value="onUpdate"
  />
</template>

<script setup lang="ts" generic="T extends string | number">
import { computed } from 'vue'
import Multiselect from 'vue-multiselect'

export type SelectOption<V extends string | number = string | number> = { value: V; title: string }

const props = withDefaults(
  defineProps<{
    modelValue: T | T[] | '' | null
    options: SelectOption<T>[]
    multiple?: boolean
    disabled?: boolean
    searchable?: boolean
    allowEmpty?: boolean
    placeholder?: string
  }>(),
  {
    multiple: false,
    disabled: false,
    searchable: true,
    allowEmpty: true,
    placeholder: 'Выберите…',
  },
)

const emit = defineEmits<{
  'update:modelValue': [T | T[] | '']
  change: []
}>()

function same(left: string | number, right: string | number) {
  return String(left) === String(right)
}

const selected = computed(() => {
  if (props.multiple) {
    const values = Array.isArray(props.modelValue) ? props.modelValue : []
    return props.options.filter((option) => values.some((value) => same(option.value, value)))
  }
  if (props.modelValue === '' || props.modelValue == null) return null
  return props.options.find((option) => same(option.value, props.modelValue as T)) ?? null
})

function onUpdate(value: SelectOption<T> | SelectOption<T>[] | null) {
  if (props.multiple) {
    emit(
      'update:modelValue',
      (Array.isArray(value) ? value : []).map((option) => option.value),
    )
  } else {
    emit('update:modelValue', value && !Array.isArray(value) ? value.value : '')
  }
  emit('change')
}
</script>
