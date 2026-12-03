<template>
  <component :is="to ? 'router-link' : 'div'" :to="to" class="inline-flex items-center gap-2.5 text-white">
    <LogoIcon class="h-8 shrink-0" />
    <span class="brand-name font-lockup text-2xl uppercase leading-none">{{ projectName }}</span>
  </component>
</template>

<script setup lang="ts">
import LogoIcon from '@/components/LogoIcon.vue'
import { projectName } from '@/brand'

defineProps<{ to?: string }>()
</script>
