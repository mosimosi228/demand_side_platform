<template>
  <div>
    <PageHeader title="Статистика" subtitle="Показы, клики и расход своих кампаний." />
    <StatsBoard />
  </div>
</template>

<script setup lang="ts">
import StatsBoard from '@/components/campaign/StatsBoard.vue'
import PageHeader from '@/components/PageHeader.vue'
</script>
