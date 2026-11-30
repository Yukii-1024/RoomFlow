import { computed, readonly, ref } from 'vue'
import { api, setToken, type LoginResponse, type Role, type User } from '@/api'

/**
 * 当前登录用户（模块级单例，非 Pinia store，避免额外样板）。
 * token 存 localStorage；用户资料只存内存，刷新后由路由守卫调用 load() 重新拉取。
 */
const user = ref<User | null>(null)
const loading = ref(false)

const isLoggedIn = computed(() => user.value !== null)

export function useAuth() {
  async function load(): Promise<User | null> {
    if (user.value) return user.value
    loading.value = true
    try {
      user.value = await api.me()
    } catch {
      user.value = null
      setToken(null)
    } finally {
      loading.value = false
    }
    return user.value
  }

  function applyLogin(resp: LoginResponse) {
    setToken(resp.access_token)
    // 登录响应只含 id/name/role，email/phone 等 Fields 留空，首次 load() 前不展示。
    user.value = { ...resp.user, email: '', phone: '', created_at: '' }
  }

  async function login(email: string, password: string) {
    const resp = await api.login({ email, password })
    applyLogin(resp)
    return resp
  }

  async function register(body: { email: string; password: string; name: string; phone?: string }) {
    const resp = await api.register(body)
    applyLogin(resp)
    return resp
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
