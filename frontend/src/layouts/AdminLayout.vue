<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import {
  BedDouble,
  Building2,
  CalendarCheck,
  CalendarRange,
  Check,
  ChevronsUpDown,
  DoorOpen,
  LayoutDashboard,
  LogOut,
  MessageSquareText,
  Settings,
} from 'lucide-vue-next'
import { useAuth } from '@/stores/auth'
import { useManagedHotels } from '@/views/manager/useManagedHotels'
import Brand from '@/components/Brand.vue'
import Button from '@/components/ui/Button.vue'
import { agentOpen, toggleAgent } from '@/stores/agent'

const auth = useAuth()
const route = useRoute()
const router = useRouter()

const { hotels, loading, failed, loadHotels } = useManagedHotels(() => Number(route.params.hotelId))
const hotelMenuOpen = ref(false)
const switchEl = ref<HTMLElement | null>(null)

// 内容区独立滚动；切换页面时滚回顶部
const mainEl = ref<HTMLElement | null>(null)
watch(() => route.path, () => mainEl.value?.scrollTo({ top: 0 }))

// 独立管理端的单店路径为 /hotels/:hotelId/...。
const currentHotelId = computed(() => {
  const id = Number(route.params.hotelId)
  return Number.isInteger(id) && id > 0 ? id : null
})
const currentHotel = computed(() => hotels.value.find((h) => h.id === currentHotelId.value) ?? null)


async function switchHotel(id: number) {
  hotelMenuOpen.value = false
  await router.push({ name: 'manager-dashboard', params: { hotelId: id } })
}

function onDocClick(e: MouseEvent) {
  if (hotelMenuOpen.value && switchEl.value && !switchEl.value.contains(e.target as Node)) hotelMenuOpen.value = false
}
function onKey(e: KeyboardEvent) {
  if (e.key === 'Escape') hotelMenuOpen.value = false
}
onMounted(() => {
  document.addEventListener('click', onDocClick)
  document.addEventListener('keydown', onKey)
})
onBeforeUnmount(() => {
  document.removeEventListener('click', onDocClick)
  document.removeEventListener('keydown', onKey)
})

async function onLogout() {
  auth.logout()
  await router.push({ name: 'login' })
}

const nav = [
  { name: 'manager-dashboard', label: '概览', icon: LayoutDashboard },
  { name: 'manager-room-status', label: '房态', icon: CalendarRange },
  { name: 'manager-bookings', label: '订单', icon: CalendarCheck },
  { name: 'manager-rooms', label: '客房', icon: DoorOpen },
  { name: 'manager-room-types', label: '房型', icon: BedDouble },
  { name: 'manager-hotel', label: '酒店设置', icon: Settings },
]

function hotelPath(name: string) {
  return { name, params: { hotelId: currentHotelId.value ?? 0 } }
}
</script>

<template>
  <div class="admin">
    <aside class="side">
      <RouterLink :to="{ name: 'manager' }" class="side-brand">
        <Brand suffix="管理端" />
      </RouterLink>

      <div v-if="hotels.length" ref="switchEl" class="switch">
        <button
          class="switch-btn"
          :aria-expanded="hotelMenuOpen"
          aria-haspopup="listbox"
          @click="hotelMenuOpen = !hotelMenuOpen"
        >
          <span class="grow switch-text">
            <span class="switch-name">{{ currentHotel?.name ?? '选择酒店' }}</span>
            <span v-if="currentHotel" class="switch-meta">
              <i class="status-dot" :class="{ 'status-dot--on': currentHotel.status === 'active' }" />
              {{ currentHotel.city }} · {{ currentHotel.status === 'active' ? '已上架' : '未上架' }}
            </span>
          </span>
          <ChevronsUpDown :size="14" class="text-tertiary" />
        </button>
        <ul v-if="hotelMenuOpen" class="switch-list" role="listbox">
          <li v-for="h in hotels" :key="h.id">
            <button role="option" :aria-selected="h.id === currentHotelId" @click="switchHotel(h.id)">
              <span class="grow">{{ h.name }}<span class="switch-list-city">{{ h.city }}</span></span>
              <Check v-if="h.id === currentHotelId" :size="14" />
            </button>
          </li>
          <li class="switch-list-foot">
            <RouterLink :to="{ name: 'manager' }" @click="hotelMenuOpen = false">全部酒店</RouterLink>
          </li>
        </ul>
      </div>

      <nav class="side-nav" aria-label="管理导航">
        <RouterLink :to="{ name: 'manager' }" class="nav-item" :class="{ 'nav-item--active': route.name === 'manager' }">
          <Building2 :size="16" :stroke-width="1.75" />
          我的酒店
        </RouterLink>
        <template v-if="currentHotel">
          <p class="nav-group">{{ currentHotel.name }}</p>
          <RouterLink
            v-for="item in nav"
            :key="item.name"
            :to="hotelPath(item.name)"
            class="nav-item"
            :class="{ 'nav-item--active': route.name === item.name }"
          >
            <component :is="item.icon" :size="16" :stroke-width="1.75" />
            {{ item.label }}
          </RouterLink>
        </template>
      </nav>

      <div class="side-tools">
        <button
          type="button"
          class="nav-item nav-item--button"
          :class="{ 'nav-item--on': agentOpen }"
          :aria-pressed="agentOpen"
          @click="toggleAgent"
        >
          <MessageSquareText :size="16" :stroke-width="1.75" />
          Agent 助手
        </button>
      </div>

      <div class="side-foot">
        <div class="side-user">
          <span class="side-user-name">{{ auth.user.value?.name }}</span>
          <span class="text-xs text-tertiary">酒店管理者</span>
        </div>
        <button class="icon-btn" aria-label="退出登录" title="退出登录" @click="onLogout">
          <LogOut :size="15" />
        </button>
      </div>
    </aside>

    <main ref="mainEl" class="main">
      <div v-if="loading" class="main-empty text-tertiary">正在加载我的酒店…</div>
      <div v-else-if="failed" class="main-empty">
        <p>加载酒店失败，请检查网络或后端服务后重试。</p>
        <Button size="sm" @click="loadHotels">重新加载</Button>
      </div>
      <RouterView
        v-else-if="auth.user.value && (currentHotel || route.name === 'manager')"
        :key="`${auth.user.value.id}:${currentHotelId ?? 'list'}:${String(route.name)}`"
      />
      <div v-else class="main-empty">
        <p class="text-secondary">酒店不存在或你无权管理这家酒店。</p>
        <Button size="sm" :to="{ name: 'manager' }">返回我的酒店</Button>
      </div>
    </main>
  </div>
</template>

<style scoped>
.admin { display: flex; height: 100%; background: var(--bg); }

.side {
  width: 224px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  background: var(--surface-muted);
  border-right: 1px solid var(--border);
  height: 100%;
  user-select: none;
}

.side-brand { display: flex; align-items: center; height: var(--appbar-h); padding: 0 20px; text-decoration: none; cursor: default; }
.side-brand:hover { text-decoration: none; }

/* ---- 酒店切换 ---- */
.switch { position: relative; padding: 0 12px 12px; }
.switch-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  background: var(--surface);
  text-align: left;
  transition: border-color 0.12s;
}
.switch-btn:hover { border-color: var(--border-strong); }
.switch-text { display: flex; flex-direction: column; gap: 1px; }
.switch-name { font-size: 13px; font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.switch-meta { display: flex; align-items: center; gap: 5px; font-size: 12px; color: var(--text-tertiary); }
.status-dot { width: 6px; height: 6px; border-radius: 50%; background: var(--text-tertiary); }
.status-dot--on { background: var(--success); }

.switch-list {
  position: absolute;
  left: 12px;
  right: 12px;
  top: calc(100% - 8px);
  z-index: 10;
  margin: 0;
  padding: 4px;
  list-style: none;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  box-shadow: var(--shadow-pop);
}
.switch-list button {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 7px 8px;
  border: 0;
  border-radius: var(--radius-sm);
  background: transparent;
  text-align: left;
  font-size: 13px;
}
.switch-list button:hover { background: var(--surface-muted); }
.switch-list-city { margin-left: 6px; color: var(--text-tertiary); font-size: 12px; }
.switch-list-foot { margin-top: 4px; padding: 6px 8px 2px; border-top: 1px solid var(--border); font-size: 12px; }

/* ---- 导航 ---- */
.side-nav { display: flex; flex-direction: column; gap: 1px; padding: 4px 12px; flex: 1; overflow-y: auto; }
.nav-group {
  margin: 14px 10px 4px;
  font-size: 12px;
  color: var(--text-tertiary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.side-tools { padding: 8px 12px; }
.nav-item {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 34px;
  padding: 0 10px;
  border-radius: var(--radius-md);
  color: var(--text-secondary);
  font-size: 14px;
  text-decoration: none;
  cursor: default;
  transition: background-color 0.12s, color 0.12s;
}
.nav-item--button { width: 100%; border: 0; background: transparent; text-align: left; }
.nav-item--on, .nav-item--on:hover { background: var(--accent-soft); color: var(--accent-text); }
.nav-item:hover { color: var(--text); background: rgba(29, 28, 26, 0.04); text-decoration: none; }
.nav-item--active,
.nav-item--active:hover {
  background: var(--surface);
  color: var(--text);
  font-weight: 500;
  box-shadow: 0 0 0 1px var(--border);
}

.side-foot {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0 12px;
  padding: 12px 4px 16px 8px;
  border-top: 1px solid var(--border);
}
.side-user { display: flex; flex-direction: column; flex: 1; min-width: 0; line-height: 1.35; }
.side-user-name { font-size: 13px; font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.icon-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  border: 0;
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--text-tertiary);
}
.icon-btn:hover { background: rgba(29, 28, 26, 0.06); color: var(--text); }

.main { flex: 1; min-width: 0; height: 100%; overflow-y: auto; padding: 0 32px; }
.main > :deep(.page) { max-width: 1280px; }
.main-empty { display: flex; flex-direction: column; align-items: flex-start; gap: 12px; padding: 48px 0; }

</style>
