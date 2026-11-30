import { createRouter, createWebHistory } from 'vue-router'
import { useAuth } from '@/stores/auth'

const routes = [
  {
    path: '/',
    component: () => import('@/layouts/SiteLayout.vue'),
    children: [
      { path: '', name: 'home', component: () => import('@/views/customer/HomeView.vue') },
      { path: 'hotels/:hotelId', name: 'hotel-detail', component: () => import('@/views/customer/HotelDetailView.vue'), props: true },
      { path: 'login', name: 'login', component: () => import('@/views/customer/LoginView.vue'), meta: { guestOnly: true } },
      { path: 'register', name: 'register', component: () => import('@/views/customer/RegisterView.vue'), meta: { guestOnly: true } },
      { path: 'bookings', name: 'bookings', component: () => import('@/views/customer/BookingsView.vue'), meta: { requiresAuth: true, role: 'customer' } },
      { path: 'bookings/:bookingId', name: 'booking-detail', component: () => import('@/views/customer/BookingDetailView.vue'), props: true, meta: { requiresAuth: true, role: 'customer' } },
      { path: 'account', name: 'account', component: () => import('@/views/customer/AccountView.vue'), meta: { requiresAuth: true, role: 'customer' } },
    ],
  },
  {
    path: '/manager',
    component: () => import('@/layouts/AdminLayout.vue'),
    meta: { requiresAuth: true, role: 'manager' },
    children: [
      { path: '', name: 'manager', component: () => import('@/views/manager/ManagerIndexView.vue') },
      { path: ':hotelId', name: 'manager-dashboard', component: () => import('@/views/manager/DashboardView.vue'), props: true },
      { path: ':hotelId/bookings', name: 'manager-bookings', component: () => import('@/views/manager/BookingsView.vue'), props: true },
      { path: ':hotelId/rooms', name: 'manager-rooms', component: () => import('@/views/manager/RoomsView.vue'), props: true },
      { path: ':hotelId/room-types', name: 'manager-room-types', component: () => import('@/views/manager/RoomTypesView.vue'), props: true },
      { path: ':hotelId/hotel', name: 'manager-hotel', component: () => import('@/views/manager/HotelSettingsView.vue'), props: true },
    ],
  },
  { path: '/:pathMatch(.*)*', name: 'not-found', component: () => import('@/views/NotFoundView.vue') },
]

export const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior: () => ({ top: 0 }),
})

// 守卫：先确保用户资料已加载（刷新页面后内存为空），再按 meta 判断。
router.beforeEach(async (to) => {
  const auth = useAuth()
  await auth.load()

  if (to.meta.requiresAuth && !auth.isLoggedIn.value) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  if (to.meta.role && !auth.hasRole(to.meta.role as 'customer' | 'manager')) {
    return { name: auth.hasRole('manager') ? 'manager' : 'home' }
  }
  if (to.meta.guestOnly && auth.isLoggedIn.value) {
    return { name: auth.hasRole('manager') ? 'manager' : 'home' }
  }
  return true
})
