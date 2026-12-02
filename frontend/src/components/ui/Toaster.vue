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
  bottom: 24px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 200;
  display: flex;
  flex-direction: column-reverse;
  gap: 8px;
  width: min(440px, calc(100vw - 32px));
  pointer-events: none;
}

/* 墨色提示条：与页面内容明确区分，颜色只落在状态图标上 */
.toast {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 10px 10px 14px;
  background: var(--ink);
  color: #f6f5f2;
  border-radius: var(--radius-md);
  box-shadow: var(--shadow-pop);
  font-size: 14px;
  pointer-events: auto;
}
.toast--success .toast-icon { color: #8cc79a; }
.toast--error .toast-icon { color: #f0a094; }
.toast--info .toast-icon { color: #9cc7d3; }

.toast-close {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: 0;
  border-radius: var(--radius-sm);
  background: transparent;
  color: rgba(246, 245, 242, 0.6);
}
.toast-close:hover { background: rgba(255, 255, 255, 0.1); color: #fff; }

.toast-enter-active, .toast-leave-active { transition: opacity 0.15s, transform 0.15s; }
.toast-enter-from, .toast-leave-to { opacity: 0; transform: translateY(6px); }
</style>
