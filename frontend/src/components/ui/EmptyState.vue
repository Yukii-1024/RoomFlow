<script setup lang="ts">
import type { Component } from 'vue'
import { Inbox } from 'lucide-vue-next'

withDefaults(defineProps<{ title?: string; description?: string; icon?: Component }>(), {
  title: '暂无数据',
  description: '',
  icon: undefined,
})
</script>

<template>
  <div class="empty">
    <component :is="icon ?? Inbox" :size="28" :stroke-width="1.5" class="empty-icon" />
    <p class="empty-title">{{ title }}</p>
    <p v-if="description" class="empty-desc">{{ description }}</p>
    <div v-if="$slots.default" class="empty-action"><slot /></div>
  </div>
</template>

<style scoped>
.empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  padding: 48px 16px;
  text-align: center;
}
.empty-icon { color: var(--text-tertiary); margin-bottom: 4px; }
.empty-title { font-size: 14px; font-weight: 500; }
.empty-desc { font-size: 13px; color: var(--text-secondary); max-width: 360px; }
.empty-action { margin-top: 8px; }
</style>
