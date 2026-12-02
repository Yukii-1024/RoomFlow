<script setup lang="ts">
import { Loader2 } from 'lucide-vue-next'

withDefaults(defineProps<{ text?: string; size?: number }>(), { text: '加载中', size: 16 })
</script>

<template>
  <div class="loading" role="status">
    <Loader2 :size="size" class="spin" />
    <span>{{ text }}</span>
  </div>
</template>

<style scoped>
.loading { display: flex; align-items: center; justify-content: center; gap: 8px; padding: 48px 16px; color: var(--text-tertiary); font-size: 13px; }
.spin { animation: spin 0.9s linear infinite; }
@keyframes spin { to { transform: rotate(360deg); } }
</style>
