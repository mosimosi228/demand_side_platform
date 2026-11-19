<template>
  <label class="block min-w-0">
    <span class="mb-1 block text-[11px] font-semibold uppercase tracking-wider text-white/45">{{ label }}</span>
    <p v-if="hint" class="mb-1.5 text-xs leading-snug text-white/40">{{ hint }}</p>
    <slot />
  </label>
</template>

<script setup lang="ts">
defineProps<{ label: string; hint?: string }>()
</script>
