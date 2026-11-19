<template>
  <div class="mb-6 flex flex-wrap items-end justify-between gap-4">
    <div>
      <p v-if="kicker" class="mb-1 text-[11px] font-semibold uppercase tracking-[0.16em] text-pink-300/80">{{ kicker }}</p>
      <h1 class="font-display break-words text-2xl text-white sm:text-3xl">{{ title }}</h1>
      <p v-if="subtitle" class="mt-2 max-w-2xl break-all text-sm text-white/50">{{ subtitle }}</p>
    </div>
    <div class="flex flex-wrap items-center gap-2">
      <slot />
    </div>
  </div>
</template>

<script setup lang="ts">
defineProps<{ title: string; subtitle?: string; kicker?: string }>()
</script>
