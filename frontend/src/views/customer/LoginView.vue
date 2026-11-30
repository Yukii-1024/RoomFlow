<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AuthLayout from './AuthLayout.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import { useAuth } from '@/stores/auth'
import { reportError } from '@/utils/error'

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
    // 登录后拉完整资料，守卫按角色跳转
    await auth.refresh()
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : null
    await router.replace(redirect ?? (auth.hasRole('manager') ? { name: 'manager' } : { name: 'home' }))
  } catch (e) {
    reportError(e, '登录失败')
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <AuthLayout title="登录" subtitle="管理预订，或进入酒店管理端">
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
