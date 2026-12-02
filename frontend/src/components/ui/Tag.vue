<script setup lang="ts">
import { computed } from 'vue'

type Tone = 'neutral' | 'success' | 'warning' | 'danger' | 'info'

const props = withDefaults(defineProps<{ tone?: Tone; dot?: boolean }>(), { tone: 'neutral', dot: false })
const cls = computed(() => ['tag', `tag--${props.tone}`, { 'tag--dot': props.dot }])
</script>

<template>
  <span :class="cls">
    <span v-if="dot" class="tag-dot" aria-hidden="true" />
    <slot />
  </span>
</template>

<style scoped>
.tag {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 22px;
  padding: 0 7px;
  border-radius: var(--radius-sm);
  font-size: 12px;
  font-weight: 500;
  white-space: nowrap;
  line-height: 1;
}
.tag-dot { width: 6px; height: 6px; border-radius: 50%; background: currentColor; flex-shrink: 0; }

/* 带圆点的状态标签不铺底色：表格里一列状态时更安静，颜色只落在圆点和文字上 */
.tag--dot { padding: 0; background: transparent !important; color: var(--text); }
.tag--dot.tag--success .tag-dot { background: var(--success); }
.tag--dot.tag--warning .tag-dot { background: var(--warning); }
.tag--dot.tag--danger .tag-dot { background: var(--danger); }
.tag--dot.tag--info .tag-dot { background: var(--accent); }
.tag--dot.tag--neutral .tag-dot { background: var(--text-tertiary); }
.tag--dot.tag--neutral { color: var(--text-secondary); }
.tag--dot.tag--danger { color: var(--danger); }

.tag--neutral { background: var(--surface-muted); color: var(--text-secondary); }
.tag--success { background: var(--success-soft); color: var(--success); }
.tag--warning { background: var(--warning-soft); color: var(--warning); }
.tag--danger { background: var(--danger-soft); color: var(--danger); }
.tag--info { background: var(--accent-soft); color: var(--accent-text); }
</style>
