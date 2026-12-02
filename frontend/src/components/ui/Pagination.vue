<script setup lang="ts">
import { computed } from 'vue'
import { ChevronLeft, ChevronRight } from 'lucide-vue-next'

const props = defineProps<{ page: number; pageSize: number; total: number }>()
const emit = defineEmits<{ change: [page: number] }>()

const pageCount = computed(() => Math.max(1, Math.ceil(props.total / props.pageSize)))

function go(p: number) {
  if (p < 1 || p > pageCount.value || p === props.page) return
  emit('change', p)
}
</script>

<template>
  <nav v-if="total > pageSize" class="pager" aria-label="分页">
    <span class="pager-info">共 <span class="num">{{ total }}</span> 条 · 第 <span class="num">{{ page }} / {{ pageCount }}</span> 页</span>
    <div class="row" style="gap: 4px">
      <button class="pager-btn" :disabled="page <= 1" aria-label="上一页" @click="go(page - 1)">
        <ChevronLeft :size="14" />
      </button>
      <button class="pager-btn" :disabled="page >= pageCount" aria-label="下一页" @click="go(page + 1)">
        <ChevronRight :size="14" />
      </button>
    </div>
  </nav>
</template>

<style scoped>
.pager { display: flex; align-items: center; justify-content: space-between; margin-top: 12px; font-size: 13px; }
.pager-info { color: var(--text-tertiary); }
.pager-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-sm);
  background: var(--surface);
  color: var(--text-secondary);
}
.pager-btn:hover:not(:disabled) { background: var(--surface-hover); border-color: var(--text-tertiary); color: var(--text); }
.pager-btn:disabled { opacity: 0.4; }
</style>
