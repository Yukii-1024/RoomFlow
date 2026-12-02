<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useAuth } from '@/stores/auth'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import { reportError } from '@/utils/error'
import { toast } from '@/components/ui/toast'

const auth = useAuth()
const u = auth.user.value!

const profile = reactive({ name: u.name, phone: u.phone })
const savingProfile = ref(false)

const pwd = reactive({ current: '', next: '', confirm: '' })
const savingPwd = ref(false)
const pwdErrors = reactive<{ current?: string; next?: string; confirm?: string }>({})

async function saveProfile() {
  if (savingProfile.value) return
  savingProfile.value = true
  try {
    await auth.updateMe({ name: profile.name.trim(), phone: profile.phone.trim() })
    toast.success('资料已更新')
  } catch (e) {
    reportError(e, '保存失败')
  } finally {
    savingProfile.value = false
  }
}

async function changePassword() {
  pwdErrors.current = pwd.current ? undefined : '请输入当前密码'
  pwdErrors.next = pwd.next.length >= 8 ? undefined : '新密码至少 8 位'
  pwdErrors.confirm = pwd.confirm === pwd.next ? undefined : '两次输入不一致'
  if (pwdErrors.current || pwdErrors.next || pwdErrors.confirm || savingPwd.value) return
  savingPwd.value = true
  try {
    await auth.changePassword(pwd.current, pwd.next)
    toast.success('密码已修改')
    pwd.current = pwd.next = pwd.confirm = ''
  } catch (e) {
    reportError(e, '修改失败')
  } finally {
    savingPwd.value = false
  }
}
</script>

<template>
  <section class="page">
    <div class="page-header">
      <div>
        <h1>账号设置</h1>
        <p class="desc">修改个人资料与登录密码。</p>
      </div>
    </div>

    <div class="settings">
      <section class="block">
        <h2 class="block-title">个人资料</h2>
        <form class="form" @submit.prevent="saveProfile">
          <Input :model-value="auth.user.value?.email ?? ''" label="邮箱" disabled hint="邮箱用于登录，暂不支持修改" />
          <Input v-model="profile.name" label="姓名" required :maxlength="100" />
          <Input v-model="profile.phone" label="手机号" :maxlength="32" />
          <div class="form-action">
            <Button type="submit" variant="primary" :disabled="savingProfile">{{ savingProfile ? '保存中…' : '保存修改' }}</Button>
          </div>
        </form>
      </section>

      <section class="block">
        <h2 class="block-title">修改密码</h2>
        <form class="form" @submit.prevent="changePassword">
          <Input v-model="pwd.current" type="password" label="当前密码" autocomplete="current-password" required :error="pwdErrors.current" />
          <Input v-model="pwd.next" type="password" label="新密码" autocomplete="new-password" hint="至少 8 位" required :error="pwdErrors.next" />
          <Input v-model="pwd.confirm" type="password" label="确认新密码" autocomplete="new-password" required :error="pwdErrors.confirm" />
          <div class="form-action">
            <Button type="submit" variant="primary" :disabled="savingPwd">{{ savingPwd ? '提交中…' : '修改密码' }}</Button>
          </div>
        </form>
      </section>
    </div>
  </section>
</template>

<style scoped>
.settings { max-width: 480px; }
.block { padding: 24px 0; }
.block:first-child { padding-top: 4px; }

.form { display: flex; flex-direction: column; gap: 14px; }
.form-action { margin-top: 4px; display: flex; }
</style>
