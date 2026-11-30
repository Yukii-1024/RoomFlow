<script setup lang="ts">
import { CheckCircle2, Info, XCircle, X } from 'lucide-vue-next'
import { toast } from './toast'

const icons = { success: CheckCircle2, error: XCircle, info: Info }
</script>

<template>
  <Teleport to="body">
    <div class="toasts" aria-live="polite">
      <TransitionGroup name="toast">
        <div v-for="t in toast.state.items" :key="t.id" class="toast" :class="`toast--${t.tone}`" role="status">
          <component :is="icons[t.tone]" :size="16" class="toast-icon" />
          <span class="grow">{{ t.message }}</span>
          <button class="toast-close" aria-label="关闭" @click="toast.dismiss(t.id)">
            <X :size="14" />
          </button>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<style scoped>
.toasts {
  position: fixed;
  top: 16px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 200;
  display: flex;
  flex-direction: column;
  gap: 8px;
  width: min(420px, calc(100vw - 32px));
  pointer-events: none;
}

.toast {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-left-width: 3px;
  border-radius: var(--radius-md);
  box-shadow: var(--shadow-pop);
  font-size: 14px;
  pointer-events: auto;
}
.toast--success { border-left-color: var(--success); }
.toast--success .toast-icon { color: var(--success); }
.toast--error { border-left-color: var(--danger); }
.toast--error .toast-icon { color: var(--danger); }
.toast--info { border-left-color: var(--accent); }
.toast--info .toast-icon { color: var(--accent); }

.toast-close {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: 0;
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--text-tertiary);
}
.toast-close:hover { background: var(--surface-muted); color: var(--text); }

.toast-enter-active, .toast-leave-active { transition: opacity 0.15s, transform 0.15s; }
.toast-enter-from, .toast-leave-to { opacity: 0; transform: translateY(-6px); }
</style>
