<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import { CalendarCheck, LogOut, UserRound } from 'lucide-vue-next'
import { useAuth } from '@/stores/auth'
import Button from '@/components/ui/Button.vue'

const auth = useAuth()
const route = useRoute()
const router = useRouter()

const name = computed(() => auth.user.value?.name ?? '')
const isActive = (path: string) => route.path.startsWith(path)

async function onLogout() {
  auth.logout()
  await router.push({ name: 'home' })
}
</script>

<template>
  <header class="site-head">
    <div class="container site-head-inner">
      <RouterLink to="/" class="brand">
        <span class="brand-mark">RF</span>
        <span class="brand-name">RoomFlow</span>
      </RouterLink>

      <nav class="site-nav" aria-label="主导航">
        <RouterLink to="/" class="nav-link" :class="{ 'nav-link--active': route.name === 'home' || route.name === 'hotel-detail' }">
          查找酒店
        </RouterLink>
        <RouterLink v-if="auth.isLoggedIn.value" to="/bookings" class="nav-link" :class="{ 'nav-link--active': isActive('/bookings') }">
          我的预订
        </RouterLink>
      </nav>

      <div class="row" style="gap: 12px">
        <template v-if="auth.isLoggedIn.value">
          <RouterLink to="/account" class="nav-link" :class="{ 'nav-link--active': isActive('/account') }">
            <UserRound :size="14" />
            {{ name || '账号' }}
          </RouterLink>
          <Button variant="ghost" size="sm" @click="onLogout">
            <LogOut :size="14" />
            退出
          </Button>
        </template>
        <template v-else>
          <RouterLink to="/login" class="nav-link">
            <UserRound :size="14" />
            登录
          </RouterLink>
          <RouterLink to="/register">
            <Button variant="primary" size="sm">注册</Button>
          </RouterLink>
        </template>
      </div>
    </div>
  </header>

  <main class="site-main">
    <div class="container">
      <RouterView />
    </div>
  </main>

  <footer class="site-foot">
    <div class="container row-between text-xs text-tertiary">
      <span>RoomFlow · 酒店房态与预订管理系统</span>
      <span class="row" style="gap: 6px"><CalendarCheck :size="12" /> 软件工程课程项目</span>
    </div>
  </footer>
</template>

<style scoped>
.site-head {
  position: sticky;
  top: 0;
  z-index: 20;
  background: var(--surface);
  border-bottom: 1px solid var(--border);
}
.site-head-inner { display: flex; align-items: center; height: 56px; gap: 32px; }

.brand { display: inline-flex; align-items: center; gap: 8px; color: var(--text); text-decoration: none; }
.brand-mark {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border-radius: var(--radius-sm);
  background: var(--text);
  color: var(--surface);
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.02em;
}
.brand-name { font-size: 15px; font-weight: 600; letter-spacing: -0.01em; }

.site-nav { display: flex; gap: 4px; flex: 1; }

.nav-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 32px;
  padding: 0 10px;
  border-radius: var(--radius-sm);
  color: var(--text-secondary);
  font-size: 14px;
  text-decoration: none;
  transition: background-color 0.12s, color 0.12s;
}
.nav-link:hover { background: var(--surface-muted); color: var(--text); text-decoration: none; }
.nav-link--active { color: var(--text); font-weight: 500; }

.site-main { flex: 1; }
.site-foot { padding: 16px 0 24px; border-top: 1px solid var(--border); margin-top: 32px; }
</style>
