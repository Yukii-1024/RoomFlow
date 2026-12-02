import type { RouteRecordRaw } from 'vue-router'

export const routes: RouteRecordRaw[] = [
  {
    path: '/',
    component: () => import('@/layouts/SiteLayout.vue'),
    children: [
      { path: '', name: 'home', component: () => import('@/views/customer/HomeView.vue') },
      { path: 'hotels/:hotelId', name: 'hotel-detail', component: () => import('@/views/customer/HotelDetailView.vue'), props: true },
      { path: 'login', name: 'login', component: () => import('@/views/auth/LoginView.vue'), meta: { guestOnly: true } },
      { path: 'register', name: 'register', component: () => import('@/views/auth/RegisterView.vue'), meta: { guestOnly: true } },
      { path: 'bookings', name: 'bookings', component: () => import('@/views/customer/BookingsView.vue'), meta: { requiresAuth: true } },
      { path: 'bookings/:bookingId', name: 'booking-detail', component: () => import('@/views/customer/BookingDetailView.vue'), props: true, meta: { requiresAuth: true } },
      { path: 'account', name: 'account', component: () => import('@/views/customer/AccountView.vue'), meta: { requiresAuth: true } },
    ],
  },
  { path: '/:pathMatch(.*)*', name: 'not-found', component: () => import('@/views/NotFoundView.vue') },
]
