<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, type RouteLocationRaw } from 'vue-router'

type Variant = 'primary' | 'secondary' | 'ghost' | 'danger'
type Size = 'sm' | 'md'

const props = withDefaults(
  defineProps<{
    variant?: Variant
    size?: Size
    type?: 'button' | 'submit' | 'reset'
    disabled?: boolean
    block?: boolean
    /** 传入时渲染为链接（避免 <a> 里套 <button>）。 */
    to?: RouteLocationRaw
  }>(),
  { variant: 'secondary', size: 'md', type: 'button', disabled: false, block: false },
)

const cls = computed(() => ['btn', `btn--${props.variant}`, `btn--${props.size}`, { 'btn--block': props.block }])
</script>

<template>
  <RouterLink v-if="to" :to="to" :class="cls"><slot /></RouterLink>
  <button v-else :type="type" :class="cls" :disabled="disabled">
    <slot />
  </button>
</template>

<style scoped>
.btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  border: 1px solid transparent;
  border-radius: var(--radius-md);
  font-weight: 500;
  white-space: nowrap;
  text-decoration: none;
  transition: background-color 0.12s, border-color 0.12s, color 0.12s;
}
.btn:hover { text-decoration: none; }
.btn--md { height: var(--control-h); padding: 0 14px; font-size: 14px; }
.btn--sm { height: var(--control-h-sm); padding: 0 10px; font-size: 13px; }

/* 主操作用墨色而不是强调色：页面里最重的元素就是要点的那个按钮 */
.btn--primary { background: var(--ink); color: #fff; }
.btn--primary:hover:not(:disabled) { background: var(--ink-hover); }
.btn--primary:active:not(:disabled) { background: #000; }

.btn--secondary { background: var(--surface); color: var(--text); border-color: var(--border-strong); }
.btn--secondary:hover:not(:disabled) { background: var(--surface-hover); border-color: var(--text-tertiary); }
.btn--secondary:active:not(:disabled) { background: var(--surface-muted); }

.btn--ghost { background: transparent; color: var(--text-secondary); }
.btn--ghost:hover:not(:disabled) { background: var(--surface-muted); color: var(--text); }

.btn--danger { background: var(--surface); color: var(--danger); border-color: var(--border-strong); }
.btn--danger:hover:not(:disabled) { background: var(--danger-soft); border-color: var(--danger); }

.btn:disabled { opacity: 0.5; }
.btn--block { width: 100%; }
</style>
