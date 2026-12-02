<script setup lang="ts" generic="T extends string | number">
/**
 * 分段切换：用于少量互斥选项的即时筛选（时间范围、订单状态）。
 * 选项超过 6 个或需要搜索时改用 Select。
 */
defineProps<{
  options: { value: T; label: string; count?: number }[]
  label?: string
}>()

const model = defineModel<T>({ required: true })
</script>

<template>
  <div class="seg" role="radiogroup" :aria-label="label">
    <button
      v-for="o in options"
      :key="o.value"
      type="button"
      role="radio"
      class="seg-item"
      :class="{ 'seg-item--on': model === o.value }"
      :aria-checked="model === o.value"
      @click="model = o.value"
    >
      {{ o.label }}
      <span v-if="o.count !== undefined" class="seg-count num">{{ o.count }}</span>
    </button>
  </div>
</template>

<style scoped>
.seg {
  display: inline-flex;
  padding: 2px;
  gap: 2px;
  background: var(--surface-muted);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
}
.seg-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 26px;
  padding: 0 10px;
  border: 0;
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--text-secondary);
  font-size: 13px;
  white-space: nowrap;
  transition: background-color 0.12s, color 0.12s;
}
.seg-item:hover { color: var(--text); }
.seg-item--on {
  background: var(--surface);
  color: var(--text);
  font-weight: 500;
  box-shadow: 0 0 0 1px var(--border), 0 1px 1px rgba(29, 28, 26, 0.04);
}
.seg-count { font-size: 12px; color: var(--text-tertiary); font-weight: 400; }
</style>
