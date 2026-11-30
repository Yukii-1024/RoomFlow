<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import {
  BedDouble,
  Building2,
  CalendarCheck,
  ChevronDown,
  DoorOpen,
  LayoutDashboard,
  LogOut,
  Settings,
} from 'lucide-vue-next'
import { api, type Hotel } from '@/api'
import { useAuth } from '@/stores/auth'
import { toast } from '@/components/ui/toast'
import { errorMessage } from '@/utils/error'

const auth = useAuth()
const route = useRoute()
const router = useRouter()

const hotels = ref<Hotel[]>([])
const hotelMenuOpen = ref(false)

// 管理端所有页面都以 /manager/:hotelId/... 开头，酒店 ID 来自路由。
const currentHotelId = computed(() => {
  const id = Number(route.params.hotelId)
  return Number.isInteger(id) && id > 0 ? id : null
})
const currentHotel = computed(() => hotels.value.find((h) => h.id === currentHotelId.value) ?? null)

async function loadHotels() {
  try {
    const res = await api.listManagedHotels()
    hotels.value = res.items
  } catch (e) {
    toast.error(errorMessage(e, '加载酒店列表失败'))
  }
}

// 登录态确认后加载；auth.load() 在守卫中调用，这里监听 user 变化即可。
watch(
  () => auth.user.value?.id,
  (id) => {
    if (id) loadHotels()
    else hotels.value = []
  },
  { immediate: true },
)

async function switchHotel(id: number) {
  hotelMenuOpen.value = false
  await router.push({ name: 'manager-dashboard', params: { hotelId: id } })
}

async function onLogout() {
  auth.logout()
  await router.push({ name: 'login' })
}

const nav = [
  { name: 'manager-dashboard', label: '概览', icon: LayoutDashboard },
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
    <aside class="admin-side">
      <RouterLink :to="{ name: 'manager' }" class="admin-brand">
        <span class="admin-brand-mark">RF</span>
        <span class="admin-brand-text">
          <strong>RoomFlow</strong>
          <small>管理端</small>
        </span>
      </RouterLink>

      <div v-if="hotels.length" class="hotel-switch" :class="{ 'hotel-switch--open': hotelMenuOpen }">
        <button class="hotel-switch-btn" :aria-expanded="hotelMenuOpen" @click="hotelMenuOpen = !hotelMenuOpen">
          <Building2 :size="14" class="text-tertiary" />
          <span class="grow hotel-switch-name">{{ currentHotel?.name ?? '选择酒店' }}</span>
          <ChevronDown :size="14" class="text-tertiary" />
        </button>
        <ul v-if="hotelMenuOpen" class="hotel-switch-list">
          <li v-for="h in hotels" :key="h.id">
            <button :class="{ active: h.id === currentHotelId }" @click="switchHotel(h.id)">{{ h.name }}</button>
          </li>
        </ul>
      </div>

      <nav class="admin-nav" aria-label="管理导航">
        <template v-if="currentHotelId">
          <RouterLink
            v-for="item in nav"
            :key="item.name"
            :to="hotelPath(item.name)"
            class="admin-nav-link"
            :class="{ 'admin-nav-link--active': route.name === item.name }"
          >
            <component :is="item.icon" :size="16" />
            {{ item.label }}
          </RouterLink>
        </template>
      </nav>

      <div class="admin-side-foot">
        <div class="admin-user">
          <span class="admin-user-name">{{ auth.user.value?.name }}</span>
          <span class="text-xs text-tertiary">酒店管理者</span>
        </div>
        <button class="admin-nav-link" @click="onLogout">
          <LogOut :size="16" />
          退出登录
        </button>
      </div>
    </aside>

    <main class="admin-main">
      <RouterView v-if="currentHotelId || route.name === 'manager'" />
      <div v-else class="admin-main-empty">
        <p class="text-secondary">请从左侧选择要管理的酒店。</p>
      </div>
    </main>
  </div>
</template>

<style scoped>
.admin { display: flex; min-height: 100vh; background: var(--bg); }

.admin-side {
  width: 232px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  background: var(--surface);
  border-right: 1px solid var(--border);
  position: sticky;
  top: 0;
  height: 100vh;
}

.admin-brand {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 14px 16px;
  border-bottom: 1px solid var(--border);
  color: var(--text);
  text-decoration: none;
}
.admin-brand-mark {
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
}
.admin-brand-text { display: flex; flex-direction: column; line-height: 1.2; }
.admin-brand-text strong { font-size: 14px; }
.admin-brand-text small { font-size: 11px; color: var(--text-tertiary); }

.hotel-switch { position: relative; padding: 12px; border-bottom: 1px solid var(--border); }
.hotel-switch-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  height: 34px;
  padding: 0 10px;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  background: var(--surface);
  font-size: 13px;
  text-align: left;
}
.hotel-switch-btn:hover { border-color: var(--border-strong); background: var(--surface-muted); }
.hotel-switch-name { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.hotel-switch-list {
  position: absolute;
  left: 12px;
  right: 12px;
  top: calc(100% - 4px);
  z-index: 10;
  margin: 0;
  padding: 4px;
  list-style: none;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  box-shadow: var(--shadow-pop);
}
.hotel-switch-list button {
  display: block;
  width: 100%;
  padding: 8px 10px;
  border: 0;
  border-radius: var(--radius-sm);
  background: transparent;
  text-align: left;
  font-size: 13px;
}
.hotel-switch-list button:hover { background: var(--surface-muted); }
.hotel-switch-list button.active { background: var(--accent-soft); color: var(--accent-text); font-weight: 500; }

.admin-nav { display: flex; flex-direction: column; gap: 2px; padding: 12px; flex: 1; }
.admin-nav-link {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 34px;
  padding: 0 10px;
  border: 0;
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--text-secondary);
  font-size: 14px;
  text-align: left;
  text-decoration: none;
  width: 100%;
}
.admin-nav-link:hover { background: var(--surface-muted); color: var(--text); text-decoration: none; }
.admin-nav-link--active { background: var(--accent-soft); color: var(--accent-text); font-weight: 500; }

.admin-side-foot { padding: 12px; border-top: 1px solid var(--border); }
.admin-user { display: flex; flex-direction: column; padding: 4px 10px 8px; }
.admin-user-name { font-size: 13px; font-weight: 500; }

.admin-main { flex: 1; min-width: 0; padding: 24px 28px 48px; }
.admin-main-empty { padding: 48px; }
</style>
