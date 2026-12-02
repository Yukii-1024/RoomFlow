<script setup lang="ts">
import Button from '@/components/ui/Button.vue'
</script>

<template>
  <div class="nf">
    <p class="nf-code num">404</p>
    <h1>页面不存在</h1>
    <p class="nf-desc">链接可能已失效，或地址输入有误。</p>
    <Button variant="primary" to="/" class="nf-action">返回首页</Button>
  </div>
</template>

<style scoped>
.nf {
  min-height: 60vh;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 40px 0;
  text-align: center;
}
.nf-code { font-family: var(--font-mono); font-size: 12px; letter-spacing: 0.08em; color: var(--text-tertiary); }
.nf-desc { color: var(--text-secondary); font-size: 13px; max-width: 340px; }
.nf-action { margin-top: 14px; }
</style>
