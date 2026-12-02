<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import { LogOut, MessageSquareText } from 'lucide-vue-next'
import { useAuth } from '@/stores/auth'
import { agentOpen, toggleAgent } from '@/stores/agent'
import Button from '@/components/ui/Button.vue'
import Brand from '@/components/Brand.vue'

const auth = useAuth()
const route = useRoute()
const router = useRouter()

const name = computed(() => auth.user.value?.name ?? '')
const isActive = (path: string) => route.path.startsWith(path)
const isAuthPage = computed(() => route.name === 'login' || route.name === 'register')

// 应用外壳固定，内容区独立滚动；切换页面时把内容区滚回顶部
const content = ref<HTMLElement | null>(null)
watch(() => route.path, () => content.value?.scrollTo({ top: 0 }))

async function onLogout() {
  auth.logout()
  await router.push({ name: 'home' })
}
</script>

<template>
  <div class="shell">
    <header class="appbar">
      <RouterLink to="/" class="appbar-brand" aria-label="RoomFlow 首页">
        <Brand />
      </RouterLink>

      <nav v-if="!isAuthPage" class="tabs" aria-label="主导航">
        <RouterLink to="/" class="tab" :class="{ 'tab--active': route.name === 'home' || route.name === 'hotel-detail' }">
          查找酒店
        </RouterLink>
        <RouterLink v-if="auth.isLoggedIn.value" to="/bookings" class="tab" :class="{ 'tab--active': isActive('/bookings') }">
          我的预订
        </RouterLink>
        <RouterLink v-if="auth.isLoggedIn.value" to="/account" class="tab" :class="{ 'tab--active': isActive('/account') }">
          账号设置
        </RouterLink>
      </nav>
      <div v-else class="grow" />

      <div class="appbar-end">
        <button
          v-if="!isAuthPage"
          type="button"
          class="bar-btn"
          :class="{ 'bar-btn--on': agentOpen }"
          :aria-pressed="agentOpen"
          title="Agent 助手"
          @click="toggleAgent"
        >
          <MessageSquareText :size="16" :stroke-width="1.75" />
          助手
        </button>
        <template v-if="auth.isLoggedIn.value">
          <span class="appbar-sep" aria-hidden="true" />
          <span class="user">
            <span class="avatar" aria-hidden="true">{{ name.slice(0, 1) || '我' }}</span>
            {{ name || '账号' }}
          </span>
          <button type="button" class="bar-btn bar-btn--icon" title="退出登录" aria-label="退出登录" @click="onLogout">
            <LogOut :size="15" />
          </button>
        </template>
        <template v-else-if="!isAuthPage">
          <span class="appbar-sep" aria-hidden="true" />
          <Button to="/login" variant="ghost" size="sm">登录</Button>
          <Button to="/register" size="sm">注册</Button>
        </template>
      </div>
    </header>

    <main ref="content" class="content">
      <div class="container">
        <RouterView />
      </div>
    </main>
  </div>
</template>

<style scoped>
.shell { display: flex; flex-direction: column; height: 100%; }

.appbar {
  flex-shrink: 0;
  display: flex;
  align-items: stretch;
  gap: 32px;
  height: var(--appbar-h);
  padding: 0 12px 0 20px;
  background: var(--surface);
  border-bottom: 1px solid var(--border);
  user-select: none;
}

.appbar-brand { display: inline-flex; align-items: center; text-decoration: none; cursor: default; }
.appbar-brand:hover { text-decoration: none; }

/* 顶部标签：底部指示线标记当前页，悬停只改文字颜色 */
.tabs { display: flex; gap: 4px; flex: 1; }
.tab {
  position: relative;
  display: inline-flex;
  align-items: center;
  padding: 0 12px;
  color: var(--text-secondary);
  font-size: 14px;
  text-decoration: none;
  cursor: default;
  transition: color 0.12s;
}
.tab:hover { color: var(--text); text-decoration: none; }
.tab--active { color: var(--text); font-weight: 600; }
.tab--active::after {
  content: "";
  position: absolute;
  left: 12px;
  right: 12px;
  bottom: -1px;
  height: 2px;
  border-radius: 1px;
  background: var(--ink);
}

.appbar-end { display: flex; align-items: center; gap: 6px; }
.appbar-sep { width: 1px; height: 20px; margin: 0 6px; background: var(--border); }

.bar-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 32px;
  padding: 0 10px;
  border: 0;
  border-radius: var(--radius-md);
  background: transparent;
  color: var(--text-secondary);
  font-size: 13px;
  transition: background-color 0.12s, color 0.12s;
}
.bar-btn:hover { background: var(--surface-muted); color: var(--text); }
.bar-btn--on { background: var(--accent-soft); color: var(--accent-text); }
.bar-btn--on:hover { background: var(--accent-soft); color: var(--accent-text); }
.bar-btn--icon { width: 32px; padding: 0; justify-content: center; }

.user { display: inline-flex; align-items: center; gap: 8px; padding: 0 4px; font-size: 13px; color: var(--text); }
.avatar {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: var(--surface-muted);
  border: 1px solid var(--border);
  color: var(--text-secondary);
  font-size: 12px;
  font-weight: 500;
}

.content { flex: 1; min-height: 0; overflow-y: auto; }
</style>
