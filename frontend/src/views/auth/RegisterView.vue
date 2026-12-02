<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import AuthLayout from './AuthLayout.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import { useAuth } from '@/stores/auth'
import { reportError } from '@/utils/error'
import { appRole, homeRouteName } from '@/app'

const auth = useAuth()
const router = useRouter()

const form = reactive({ name: '', email: '', phone: '', password: '', confirm: '' })
const errors = reactive<Record<string, string | undefined>>({})
const submitting = ref(false)

function validate(): boolean {
  errors.name = !form.name.trim() ? '请输入姓名' : undefined
  errors.email = !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email.trim()) ? '请输入有效邮箱' : undefined
  errors.phone = form.phone && !/^1\d{10}$/.test(form.phone) ? '请输入 11 位手机号' : undefined
  errors.password = form.password.length < 8 ? '密码至少 8 位' : undefined
  errors.confirm = form.confirm !== form.password ? '两次输入的密码不一致' : undefined
  return !errors.name && !errors.email && !errors.password && !errors.confirm && !errors.phone
}

async function onSubmit() {
  if (!validate() || submitting.value) return
  submitting.value = true
  try {
    await auth.register({ email: form.email.trim(), password: form.password, name: form.name.trim(), phone: form.phone })
    await router.replace({ name: homeRouteName })
  } catch (e) {
    reportError(e, '注册失败')
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <AuthLayout
    :title="appRole === 'manager' ? '注册管理者账号' : '注册顾客账号'"
    :subtitle="appRole === 'manager' ? '注册后创建自己的酒店，添加房型、客房并上架' : '创建顾客账号，在线预订房间'"
  >
    <form class="col" novalidate @submit.prevent="onSubmit">
      <Input v-model="form.name" label="姓名" placeholder="张三" autocomplete="name" required :error="errors.name" />
      <Input v-model="form.email" type="email" label="邮箱" placeholder="you@example.com" autocomplete="email" required :error="errors.email" />
      <Input v-model="form.phone" label="手机号（选填）" placeholder="13800138000" autocomplete="tel" :maxlength="11" :error="errors.phone" />
      <Input v-model="form.password" type="password" label="密码" hint="至少 8 位" autocomplete="new-password" required :error="errors.password" />
      <Input v-model="form.confirm" type="password" label="确认密码" autocomplete="new-password" required :error="errors.confirm" />
      <Button type="submit" variant="primary" block :disabled="submitting">
        {{ submitting ? '注册中…' : '注册' }}
      </Button>
    </form>
    <template #footer>
      已有账号？<RouterLink to="/login">登录</RouterLink>
    </template>
  </AuthLayout>
</template>
