import type { RouteRecordRaw } from 'vue-router'

export const routes: RouteRecordRaw[] = [
  { path: '/login', name: 'login', component: () => import('@/views/auth/LoginView.vue'), meta: { guestOnly: true } },
  { path: '/register', name: 'register', component: () => import('@/views/auth/RegisterView.vue'), meta: { guestOnly: true } },
  {
    path: '/',
    component: () => import('@/layouts/AdminLayout.vue'),
    meta: { requiresAuth: true },
    children: [
      { path: '', name: 'manager', component: () => import('@/views/manager/ManagerIndexView.vue') },
      { path: 'hotels/:hotelId', name: 'manager-dashboard', component: () => import('@/views/manager/DashboardView.vue'), props: true },
      { path: 'hotels/:hotelId/room-status', name: 'manager-room-status', component: () => import('@/views/manager/RoomMatrixView.vue'), props: true },
      { path: 'hotels/:hotelId/bookings', name: 'manager-bookings', component: () => import('@/views/manager/BookingsView.vue'), props: true },
      { path: 'hotels/:hotelId/rooms', name: 'manager-rooms', component: () => import('@/views/manager/RoomsView.vue'), props: true },
      { path: 'hotels/:hotelId/room-types', name: 'manager-room-types', component: () => import('@/views/manager/RoomTypesView.vue'), props: true },
      { path: 'hotels/:hotelId/hotel', name: 'manager-hotel', component: () => import('@/views/manager/HotelSettingsView.vue'), props: true },
    ],
  },
  { path: '/:pathMatch(.*)*', name: 'not-found', component: () => import('@/views/NotFoundView.vue') },
]
