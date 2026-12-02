<script setup lang="ts">
defineProps<{ description?: string }>()
</script>

<template>
  <table class="table">
    <thead>
      <slot name="head" />
    </thead>
    <tbody>
      <slot />
    </tbody>
  </table>
  <p v-if="description" class="table-desc">{{ description }}</p>
</template>

<style scoped>
.table {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
}
.table :deep(th) {
  height: 38px;
  padding: 0 14px;
  text-align: left;
  font-size: 12px;
  font-weight: 500;
  color: var(--text-tertiary);
  border-bottom: 1px solid var(--border);
  white-space: nowrap;
}
.table :deep(td) {
  padding: 11px 14px;
  border-bottom: 1px solid var(--border);
  vertical-align: middle;
}
.table :deep(th.text-right),
.table :deep(td.text-right) { text-align: right; }
.table :deep(tbody tr:last-child td) { border-bottom: 0; }
.table :deep(tbody tr) { transition: background-color 0.1s; }
.table :deep(tbody tr:hover) { background: var(--surface-hover); }
.table :deep(tfoot td) { font-weight: 500; background: var(--surface-muted); }

.table-desc { margin: 8px 0 0; font-size: 12px; color: var(--text-tertiary); }
</style>
