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
  padding: 10px 12px;
  text-align: left;
  font-size: 12px;
  font-weight: 500;
  color: var(--text-secondary);
  background: var(--surface-muted);
  border-bottom: 1px solid var(--border);
  white-space: nowrap;
}
.table :deep(td) {
  padding: 12px;
  border-bottom: 1px solid var(--border);
  vertical-align: middle;
}
.table :deep(tbody tr:last-child td) { border-bottom: 0; }
.table :deep(tbody tr:hover td) { background: var(--surface); }
.table :deep(tfoot td) { font-weight: 500; background: var(--surface-muted); }

.table-desc { margin: 8px 0 0; font-size: 12px; color: var(--text-tertiary); }
</style>
