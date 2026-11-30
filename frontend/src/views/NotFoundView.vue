<script setup lang="ts">
import { RouterLink } from 'vue-router'
import Button from '@/components/ui/Button.vue'
</script>

<template>
  <div class="nf">
    <p class="nf-code num">404</p>
    <h1>页面不存在</h1>
    <p class="text-secondary" style="margin-top: 4px">链接可能已失效，或地址输入有误。</p>
    <RouterLink to="/" style="margin-top: 16px"><Button variant="primary">返回首页</Button></RouterLink>
  </div>
</template>

<style scoped>
.nf { min-height: 70vh; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 4px; }
.nf-code { font-size: 48px; font-weight: 600; color: var(--text-tertiary); line-height: 1; }
</style>
