<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { MapPin, Search } from 'lucide-vue-next'
import { api, type Hotel } from '@/api'
import Button from '@/components/ui/Button.vue'
import Pagination from '@/components/ui/Pagination.vue'
import Loading from '@/components/ui/Loading.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import { addDays, formatShort, today } from '@/utils/format'
import { FACILITY_LABELS, labelList } from '@/utils/status'
import { reportError } from '@/utils/error'


const checkIn = ref(addDays(today(), 1))
const checkOut = ref(addDays(today(), 2))
const guests = ref(2)
const city = ref('')
const keyword = ref('')
const applied = reactive({ city: '', keyword: '' })

const hotels = ref<Hotel[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 12
const loading = ref(false)

const nights = computed(() => Math.max(1, Math.round((new Date(checkOut.value).getTime() - new Date(checkIn.value).getTime()) / 86_400_000)))

const guestsOptions = [1, 2, 3, 4, 5, 6].map((n) => ({ value: n, label: `${n} 位` }))

async function load() {
  loading.value = true
  try {
    const res = await api.listHotels({ city: applied.city, keyword: applied.keyword, page: page.value, page_size: pageSize })
    hotels.value = res.items
    total.value = res.total
  } catch (e) {
    reportError(e, '加载酒店列表失败')
  } finally {
    loading.value = false
  }
}

function search() {
  applied.city = city.value.trim()
  applied.keyword = keyword.value.trim()
  page.value = 1
  load()
}

// 入住日期不能早于今天；退房日期必须晚于入住日期
watch(checkIn, (v) => {
  if (v && checkOut.value <= v) checkOut.value = addDays(v, 1)
})

function onPageChange(p: number) {
  page.value = p
  load()
}

onMounted(load)
</script>

<template>
  <section class="page">
    <div class="hero">
      <h1>查找酒店</h1>
      <p class="text-secondary">选择日期与人数，查看可预订的房型。</p>
      <form class="search" @submit.prevent="search">
        <label class="search-field search-field--date">
          <span class="search-label">入住</span>
          <input type="date" class="field-input" :min="today()" :value="checkIn" @input="checkIn = ($event.target as HTMLInputElement).value" />
        </label>
        <label class="search-field">
          <span class="search-label">退房</span>
          <input type="date" class="field-input" :value="checkOut" :min="addDays(checkIn, 1)" @input="checkOut = ($event.target as HTMLInputElement).value" />
        </label>
        <label class="search-field">
          <span class="search-label">人数</span>
          <select class="field-input" :value="guests" @change="guests = Number(($event.target as HTMLSelectElement).value)">
            <option v-for="g in guestsOptions" :key="g.value" :value="g.value">{{ g.label }}</option>
          </select>
        </label>
        <label class="search-field grow">
          <span class="search-label">城市</span>
          <input v-model="city" type="text" class="field-input" placeholder="全部城市" />
        </label>
        <label class="search-field grow">
          <span class="search-label">关键词</span>
          <input v-model="keyword" type="text" class="field-input" placeholder="酒店名称" />
        </label>
        <Button type="submit" variant="primary" class="search-btn">
          <Search :size="14" />
          查询
        </Button>
      </form>
      <p class="text-xs text-tertiary search-meta">{{ formatShort(checkIn) }} 入住 · {{ formatShort(checkOut) }} 退房 · 共 {{ nights }} 晚</p>
    </div>

    <div v-if="loading"><Loading /></div>
    <EmptyState v-else-if="hotels.length === 0" title="没有找到符合条件的酒店" description="试试更换城市或关键词。">
      <Button variant="secondary" size="sm" @click="() => { city = ''; keyword = ''; search() }">清除筛选</Button>
    </EmptyState>
    <template v-else>
      <div class="hotel-grid">
        <RouterLink v-for="h in hotels" :key="h.id" :to="{ name: 'hotel-detail', params: { hotelId: h.id }, query: { check_in: checkIn, check_out: checkOut, guests } }" class="hotel-card">
          <div class="hotel-card-body">
            <div class="row-between">
              <h3>{{ h.name }}</h3>
              <span class="text-xs text-tertiary">{{ h.city }}</span>
            </div>
            <p class="hotel-addr row" style="gap: 4px"><MapPin :size="12" />{{ h.address || h.city }}</p>
            <p class="hotel-desc">{{ h.description }}</p>
            <ul v-if="h.facilities.length" class="chips">
              <li v-for="f in labelList(h.facilities, FACILITY_LABELS).slice(0, 4)" :key="f" class="chip">{{ f }}</li>
              <li v-if="h.facilities.length > 4" class="chip">+{{ h.facilities.length - 4 }}</li>
            </ul>
          </div>
          <div class="hotel-card-foot">
            <span class="text-xs text-secondary">点击查看房型与价格</span>
          </div>
        </RouterLink>
      </div>
      <Pagination :page="page" :page-size="pageSize" :total="total" @change="onPageChange" />
    </template>
  </section>
</template>

<style scoped>
.hero { padding: 8px 0 24px; display: flex; flex-direction: column; gap: 12px; }
.hero h1 { font-size: 24px; }
.search {
  display: grid;
  grid-template-columns: 150px 150px 96px 1fr 1fr auto;
  align-items: end;
  gap: 12px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
}
.search-field { display: flex; flex-direction: column; gap: 4px; min-width: 0; }
.search-field--date .field-input { min-width: 0; }
.search-field > .grow { flex: none; }
@media (max-width: 900px) {
  .search { grid-template-columns: 1fr 1fr; }
  .search-btn { grid-column: span 2; }
}
.search-label { font-size: 12px; color: var(--text-secondary); }
.search-btn { height: 36px; }
.search-meta { margin-top: -4px; }

.field-input {
  height: 36px;
  padding: 0 10px;
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-md);
  min-width: 0;
  width: 100%;
}
.field-input:focus { outline: none; border-color: var(--accent); box-shadow: 0 0 0 3px var(--accent-soft); }

.hotel-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(280px, 1fr)); gap: 16px; }
.hotel-card {
  display: flex;
  flex-direction: column;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  color: var(--text);
  text-decoration: none;
  transition: border-color 0.12s;
}
.hotel-card:hover { border-color: var(--border-strong); text-decoration: none; }
.hotel-card-body { padding: 16px; display: flex; flex-direction: column; gap: 8px; flex: 1; }
.hotel-addr { font-size: 13px; color: var(--text-secondary); }
.hotel-desc {
  font-size: 13px;
  color: var(--text-secondary);
  line-height: 1.5;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.hotel-card-foot { padding: 12px 16px; border-top: 1px solid var(--border); }

.chips { display: flex; flex-wrap: wrap; gap: 6px; list-style: none; margin: 0; padding: 0; }
.chip {
  font-size: 12px;
  color: var(--text-secondary);
  background: var(--surface-muted);
  padding: 2px 8px;
  border-radius: var(--radius-sm);
}
</style>
