import { computed, readonly, ref } from 'vue'
import { ApiError, api, getToken, setToken, type Role, type User } from '@/api'
import { appRole } from '@/app'

/**
 * 每个应用独立的登录状态；凭证按顾客 / 管理者分别保存在 localStorage。
 * 用户资料只存内存，刷新后由路由守卫调用 load() 重新拉取。
 */
const user = ref<User | null>(null)
const loading = ref(false)

const isLoggedIn = computed(() => user.value !== null)

export function useAuth() {
  async function load(): Promise<User | null> {
    if (user.value || !getToken()) return user.value
    loading.value = true
    try {
      user.value = await api.me()
      if (user.value.role !== appRole) logout()
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) logout()
      else throw e
    } finally {
      loading.value = false
    }
    return user.value
  }

  async function login(email: string, password: string) {
    const resp = await api.login({ email, password })
    setToken(resp.access_token)
    try {
      user.value = await api.me()
    } catch (e) {
      logout()
      throw e
    }
    return resp
  }

  async function register(body: { email: string; password: string; name: string; phone?: string }) {
    const registered = await api.register(body)
    await login(body.email, body.password)
    return registered
  }

  function logout() {
    setToken(null)
    user.value = null
  }

  /** 修改姓名/电话，成功后用响应直接更新缓存。 */
  async function updateMe(body: { name?: string; phone?: string }) {
    user.value = await api.updateMe(body)
    return user.value
  }

  async function changePassword(currentPassword: string, newPassword: string) {
    await api.changePassword({ current_password: currentPassword, new_password: newPassword })
  }

  /** 清空缓存并重新拉取资料（修改资料后调用）。 */
  async function refresh(): Promise<User | null> {
    user.value = null
    return load()
  }

  function hasRole(...roles: Role[]): boolean {
    const r = user.value?.role
    return r !== undefined && roles.includes(r)
  }

  return {
    user: readonly(user),
    loading: readonly(loading),
    isLoggedIn,
    load,
    login,
    register,
    logout,
    refresh,
    updateMe,
    changePassword,
    hasRole,
  }
}
