<template>
  <div class="flex justify-end gap-2 sm:col-span-2">
    <button class="btn btn-danger" type="button" @click="$emit('remove')">Удалить настройки</button>
    <button class="btn btn-primary" :disabled="busy">{{ busy ? 'Сохранение…' : 'Записать' }}</button>
  </div>
</template>

<script setup lang="ts">
defineProps<{ busy: boolean }>()
defineEmits<{ remove: [] }>()
</script>
