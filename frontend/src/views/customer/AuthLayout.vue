<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { ArrowLeft } from 'lucide-vue-next'

defineProps<{ title: string; subtitle?: string }>()
</script>

<template>
  <div class="auth">
    <div class="auth-panel">
      <RouterLink to="/" class="auth-back">
        <ArrowLeft :size="14" />
        返回首页
      </RouterLink>
      <div class="auth-brand">
        <span class="auth-brand-mark">RF</span>
        RoomFlow
      </div>
      <header class="auth-head">
        <h1>{{ title }}</h1>
        <p v-if="subtitle" class="text-secondary">{{ subtitle }}</p>
      </header>
      <slot />
      <footer v-if="$slots.footer" class="auth-foot">
        <slot name="footer" />
      </footer>
    </div>
  </div>
</template>

<style scoped>
.auth {
  min-height: 100vh;
  display: flex;
  justify-content: center;
  align-items: flex-start;
  padding: 10vh 16px 32px;
  background: var(--bg);
}
.auth-panel {
  width: 100%;
  max-width: 400px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  padding: 28px 32px 32px;
}
.auth-back {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 13px;
  color: var(--text-secondary);
  margin-bottom: 20px;
}
.auth-back:hover { color: var(--text); text-decoration: none; }
.auth-brand {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  font-weight: 600;
  margin-bottom: 16px;
}
.auth-brand-mark {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border-radius: var(--radius-sm);
  background: var(--text);
  color: var(--surface);
  font-size: 10px;
  font-weight: 700;
}
.auth-head { margin-bottom: 20px; display: flex; flex-direction: column; gap: 4px; }
.auth-foot {
  margin-top: 20px;
  padding-top: 16px;
  border-top: 1px solid var(--border);
  font-size: 13px;
  color: var(--text-secondary);
  text-align: center;
}
</style>
