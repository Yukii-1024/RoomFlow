import { createRouter, createWebHistory } from 'vue-router'
import { routes as customerRoutes } from './customer'
import { routes as managerRoutes } from './manager'
import { homeRouteName } from '@/app'
import { useAuth } from '@/stores/auth'

export const router = createRouter({
  history: createWebHistory(),
  routes: import.meta.env.MODE === 'manager' ? managerRoutes : customerRoutes,
  scrollBehavior: () => ({ top: 0 }),
})

// 守卫：先确保用户资料已加载（刷新页面后内存为空），再按 meta 判断。
router.beforeEach(async (to) => {
  const auth = useAuth()
  await auth.load()

  if (to.meta.requiresAuth && !auth.isLoggedIn.value) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  if (to.meta.guestOnly && auth.isLoggedIn.value) {
    return { name: homeRouteName }
  }
  return true
})
