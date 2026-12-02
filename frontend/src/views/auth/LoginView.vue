<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AuthLayout from './AuthLayout.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import { useAuth } from '@/stores/auth'
import { reportError } from '@/utils/error'
import { appRole, homeRouteName } from '@/app'

const auth = useAuth()
const route = useRoute()
const router = useRouter()

const form = reactive({ email: '', password: '' })
const errors = reactive<{ email?: string; password?: string }>({})
const submitting = ref(false)

function validate(): boolean {
  errors.email = !form.email.trim() ? '请输入邮箱' : undefined
  errors.password = !form.password ? '请输入密码' : undefined
  return !errors.email && !errors.password
}

async function onSubmit() {
  if (!validate() || submitting.value) return
  submitting.value = true
  try {
    await auth.login(form.email.trim(), form.password)
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : ''
    const destination = redirect.startsWith('/') && !redirect.startsWith('//') ? router.resolve(redirect) : null
    await router.replace(destination && destination.name !== 'not-found' && !destination.meta.guestOnly
      ? destination.fullPath
      : { name: homeRouteName })
  } catch (e) {
    reportError(e, '登录失败')
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <AuthLayout
    :title="appRole === 'manager' ? '管理者登录' : '顾客登录'"
    :subtitle="appRole === 'manager' ? '登录后管理自己的酒店、客房与订单' : '登录顾客账号，预订酒店与管理行程'"
  >
    <form class="col" novalidate @submit.prevent="onSubmit">
      <Input v-model="form.email" type="email" label="邮箱" placeholder="you@example.com" autocomplete="email" required :error="errors.email" />
      <Input v-model="form.password" type="password" label="密码" autocomplete="current-password" required :error="errors.password" />
      <Button type="submit" variant="primary" block :disabled="submitting">
        {{ submitting ? '登录中…' : '登录' }}
      </Button>
    </form>
    <template #footer>
      还没有账号？<RouterLink to="/register">注册</RouterLink>
    </template>
  </AuthLayout>
</template>
