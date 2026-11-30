<script setup lang="ts">
import { computed } from 'vue'

type Tone = 'neutral' | 'success' | 'warning' | 'danger' | 'info'

const props = withDefaults(defineProps<{ tone?: Tone; dot?: boolean }>(), { tone: 'neutral', dot: false })
const cls = computed(() => ['tag', `tag--${props.tone}`])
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
  padding: 0 8px;
  border-radius: var(--radius-sm);
  font-size: 12px;
  font-weight: 500;
  white-space: nowrap;
  line-height: 1;
}
.tag-dot { width: 6px; height: 6px; border-radius: 50%; background: currentColor; }

.tag--neutral { background: var(--surface-muted); color: var(--text-secondary); }
.tag--success { background: var(--success-soft); color: var(--success); }
.tag--warning { background: var(--warning-soft); color: var(--warning); }
.tag--danger { background: var(--danger-soft); color: var(--danger); }
.tag--info { background: var(--accent-soft); color: var(--accent-text); }
</style>
