<template>
  <div>
    <p class="text-[11px] font-semibold uppercase tracking-wider text-white/40">{{ label }}</p>
    <p class="mt-1 text-sm text-white">{{ value }}</p>
  </div>
</template>

<script setup lang="ts">
defineProps<{ label: string; value: string }>()
</script>
