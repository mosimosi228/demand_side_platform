<template>
  <img v-if="src" :src="src" alt="QR для приложения" width="220" height="220" class="h-52 w-52 rounded-2xl bg-white p-2" />
</template>

<script setup lang="ts">
import QRCode from 'qrcode'
import { ref, watch } from 'vue'

const props = defineProps<{ value: string }>()
const src = ref('')

async function draw(value: string) {
  src.value = value ? await QRCode.toDataURL(value, { margin: 1, width: 220, errorCorrectionLevel: 'M' }) : ''
}

watch(() => props.value, (value) => void draw(value), { immediate: true })
</script>
