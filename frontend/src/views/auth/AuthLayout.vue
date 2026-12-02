<script setup lang="ts">
import Brand from '@/components/Brand.vue'
import { appRole } from '@/app'
defineProps<{ title: string; subtitle?: string }>()
</script>

<template>
  <div :class="appRole === 'manager' ? 'auth-window' : 'auth-inline'">
    <div class="auth">
      <RouterLink v-if="appRole === 'manager'" to="/" class="auth-brand">
        <Brand suffix="管理端" />
      </RouterLink>
      <div class="auth-panel">
        <header class="auth-head">
          <h1>{{ title }}</h1>
          <p v-if="subtitle" class="text-secondary text-sm">{{ subtitle }}</p>
        </header>
        <slot />
      </div>
      <p v-if="$slots.footer" class="auth-foot">
        <slot name="footer" />
      </p>
    </div>
  </div>
</template>

<style scoped>
/* 独立窗口（管理端登录）自己负责滚动 */
.auth-window { height: 100%; overflow-y: auto; }
.auth-window .auth { min-height: 100%; }
.auth-inline .auth { min-height: calc(100vh - var(--appbar-h)); }

/* 管理端登录页没有应用外壳，占满窗口居中；顾客端在内容区内居中 */
.auth {
  display: flex;
  flex-direction: column;
  justify-content: center;
  max-width: 400px;
  margin: 0 auto;
  padding: 48px 16px;
}
.auth-brand { display: flex; justify-content: center; margin-bottom: 24px; text-decoration: none; cursor: default; }
.auth-brand:hover { text-decoration: none; }
.auth-panel {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  padding: 28px;
}
.auth-head { margin-bottom: 20px; display: flex; flex-direction: column; gap: 4px; }
.auth-head h1 { font-size: 18px; }
.auth-foot {
  margin-top: 16px;
  font-size: 13px;
  color: var(--text-secondary);
  text-align: center;
}
</style>
