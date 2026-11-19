<template>
  <span class="badge" :class="tone">{{ STATUS_LABEL[status] || status }}</span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { STATUS_LABEL } from '@/catalog'

const props = defineProps<{ status: string }>()

const tone = computed(() => {
  if (props.status === 'active') return 'badge-ok'
  if (props.status === 'moderated') return 'badge-wait'
  if (props.status === 'blocked' || props.status === 'deleted') return 'badge-bad'
  return 'badge-off'
})
</script>
