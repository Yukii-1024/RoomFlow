<script setup lang="ts">
/** 文字标识：衬线字体的 RoomFlow，可附带一个小号说明（如“管理端”）。不使用图形标。 */
defineProps<{ suffix?: string }>()
</script>

<template>
  <span class="brand">
    <span class="brand-word">RoomFlow</span>
    <span v-if="suffix" class="brand-suffix">{{ suffix }}</span>
  </span>
</template>

<style scoped>
.brand { display: inline-flex; align-items: baseline; gap: 8px; color: var(--text); }
.brand-word {
  font-family: var(--font-display);
  font-size: 18px;
  font-weight: 600;
  letter-spacing: -0.01em;
  line-height: 1;
}
.brand-suffix {
  font-size: 12px;
  color: var(--text-tertiary);
  padding-left: 8px;
  border-left: 1px solid var(--border-strong);
  line-height: 1;
}
</style>
