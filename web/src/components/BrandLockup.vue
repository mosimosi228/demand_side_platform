<template>
  <component :is="to ? 'router-link' : 'div'" :to="to" class="inline-flex items-center gap-2.5 text-white">
    <LogoIcon class="h-8 shrink-0" />
    <span class="font-lockup text-2xl uppercase leading-none">MindAd</span>
  </component>
</template>

<script setup lang="ts">
import LogoIcon from '@/components/LogoIcon.vue'

defineProps<{ to?: string }>()
</script>
