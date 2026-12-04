<template>
  <span
    class="text-on-accent inline-grid shrink-0 place-items-center rounded-full bg-[var(--color-pink)] font-semibold leading-none"
    :class="size === 'lg' ? 'h-16 w-16 text-lg' : size === 'sm' ? 'h-5 w-5 text-[8px]' : 'h-9 w-9 text-xs'"
    aria-hidden="true"
  >{{ letters }}</span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { initials } from '@/avatar'

const props = defineProps<{ name?: string; size?: 'sm' | 'lg' }>()
const letters = computed(() => initials(props.name))
</script>
