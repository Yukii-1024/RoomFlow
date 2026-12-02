<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { ArrowRight, Search } from 'lucide-vue-next'
import { api, type Hotel } from '@/api'
import Button from '@/components/ui/Button.vue'
import Pagination from '@/components/ui/Pagination.vue'
import Loading from '@/components/ui/Loading.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import { addDays, nightsBetween, today } from '@/utils/format'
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

const nights = computed(() => Math.max(1, nightsBetween(checkIn.value, checkOut.value)))
const hasFilter = computed(() => !!(applied.city || applied.keyword))

const guestsOptions = [1, 2, 3, 4, 5, 6]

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

function clearFilter() {
  city.value = ''
  keyword.value = ''
  search()
}

// 入住日期不能早于今天；退房日期必须晚于入住日期
watch(checkIn, (v) => {
  if (v && checkOut.value <= v) checkOut.value = addDays(v, 1)
})

function onPageChange(p: number) {
  page.value = p
  load()
}

function value(e: Event) {
  return (e.target as HTMLInputElement | HTMLSelectElement).value
}

onMounted(load)
</script>

<template>
  <section class="page">
    <header class="intro">
      <h1>查找酒店</h1>
      <p class="text-secondary text-sm">先选好日期和人数，酒店详情页会按这些条件显示可订房型与总价。</p>
    </header>

    <form class="search" role="search" @submit.prevent="search">
      <label class="seg seg--wide">
        <span class="seg-label">城市</span>
        <input v-model="city" type="text" class="seg-input" placeholder="全部城市" />
      </label>
      <label class="seg seg--wide">
        <span class="seg-label">酒店名称</span>
        <input v-model="keyword" type="text" class="seg-input" placeholder="不限" />
      </label>
      <label class="seg">
        <span class="seg-label">入住</span>
        <input type="date" class="seg-input num" :min="today()" :value="checkIn" @input="checkIn = value($event)" />
      </label>
      <label class="seg">
        <span class="seg-label">退房 <span class="seg-hint num">共 {{ nights }} 晚</span></span>
        <input type="date" class="seg-input num" :min="addDays(checkIn, 1)" :value="checkOut" @input="checkOut = value($event)" />
      </label>
      <label class="seg seg--narrow">
        <span class="seg-label">人数</span>
        <select class="seg-input" :value="guests" @change="guests = Number(value($event))">
          <option v-for="g in guestsOptions" :key="g" :value="g">{{ g }} 位</option>
        </select>
      </label>
      <div class="search-action">
        <Button type="submit" variant="primary">
          <Search :size="15" />
          查询
        </Button>
      </div>
    </form>

    <div class="results-head">
      <h2>
        <template v-if="loading">正在查询…</template>
        <template v-else>
          {{ applied.city || '全部城市' }}<template v-if="applied.keyword"> · “{{ applied.keyword }}”</template>
          <span class="results-count num">{{ total }} 家酒店</span>
        </template>
      </h2>
      <button v-if="hasFilter && !loading" type="button" class="link-btn" @click="clearFilter">清除筛选</button>
    </div>

    <div v-if="loading"><Loading /></div>
    <EmptyState
      v-else-if="hotels.length === 0"
      :title="hasFilter ? '没有找到符合条件的酒店' : '暂无可预订的酒店'"
      :description="hasFilter ? '换一个城市，或去掉酒店名称再试。' : '酒店上架后会显示在这里。'"
    >
      <Button v-if="hasFilter" size="sm" @click="clearFilter">清除筛选</Button>
    </EmptyState>
    <template v-else>
      <ul class="hotels">
        <li v-for="h in hotels" :key="h.id">
          <RouterLink
            :to="{ name: 'hotel-detail', params: { hotelId: h.id }, query: { check_in: checkIn, check_out: checkOut, guests } }"
            class="hotel"
          >
            <span class="hotel-city">{{ h.city }}</span>
            <span class="hotel-main">
              <span class="hotel-name">{{ h.name }}</span>
              <span v-if="h.address" class="hotel-addr">{{ h.address }}</span>
              <span v-if="h.description" class="hotel-desc">{{ h.description }}</span>
              <ul v-if="h.facilities.length" class="inline-list hotel-fac">
                <li v-for="f in labelList(h.facilities, FACILITY_LABELS).slice(0, 6)" :key="f">{{ f }}</li>
                <li v-if="h.facilities.length > 6">等 {{ h.facilities.length }} 项设施</li>
              </ul>
            </span>
            <span class="hotel-go">
              查看房型
              <ArrowRight :size="14" />
            </span>
          </RouterLink>
        </li>
      </ul>
      <Pagination :page="page" :page-size="pageSize" :total="total" @change="onPageChange" />
    </template>
  </section>
</template>

<style scoped>
.intro { display: flex; flex-direction: column; gap: 6px; margin-bottom: 20px; }

/* ---- 搜索条：一条连续的白色条带，字段间以竖线分隔 ---- */
.search {
  display: flex;
  align-items: stretch;
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-lg);
}
.seg {
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 2px;
  flex: 1 1 150px;
  min-width: 0;
  padding: 10px 14px;
  border-right: 1px solid var(--border);
  cursor: text;
  transition: background-color 0.12s;
}
.seg:first-child { border-radius: var(--radius-lg) 0 0 var(--radius-lg); }
.seg--wide { flex-basis: 200px; }
.seg--narrow { flex: 0 0 104px; }
.seg:hover { background: var(--surface-hover); }
.seg:focus-within { background: var(--accent-soft); }
.seg-label { font-size: 12px; color: var(--text-tertiary); display: flex; gap: 6px; }
.seg-hint { color: var(--accent-text); }
.seg-input {
  width: 100%;
  min-width: 0;
  height: 24px;
  padding: 0;
  border: 0;
  background: transparent;
  font-size: 14px;
  font-weight: 500;
  color: var(--text);
}
.seg-input:focus { outline: none; box-shadow: none; }
.seg-input::placeholder { color: var(--text-tertiary); font-weight: 400; }
select.seg-input { appearance: none; cursor: pointer; }
.search-action { display: flex; align-items: center; padding: 0 10px; }
.search-action .btn { height: 40px; padding: 0 18px; }

/* ---- 结果 ---- */
.results-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin: 32px 0 12px;
}
.results-count { margin-left: 8px; font-weight: 400; font-size: 13px; color: var(--text-tertiary); }
.link-btn {
  border: 0;
  padding: 0;
  background: none;
  font-size: 13px;
  color: var(--accent-text);
}
.link-btn:hover { text-decoration: underline; text-underline-offset: 3px; }

.hotels {
  list-style: none;
  margin: 0;
  padding: 0;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
}
.hotels > li + li { border-top: 1px solid var(--border); }
.hotel {
  display: grid;
  grid-template-columns: 72px 1fr auto;
  gap: 20px;
  align-items: start;
  padding: 20px;
  color: var(--text);
  text-decoration: none;
  transition: background-color 0.12s;
}
.hotels > li:first-child .hotel { border-radius: var(--radius-lg) var(--radius-lg) 0 0; }
.hotels > li:last-child .hotel { border-radius: 0 0 var(--radius-lg) var(--radius-lg); }
.hotel:hover { background: var(--surface-hover); text-decoration: none; }
.hotel-city { font-size: 13px; color: var(--text-tertiary); padding-top: 3px; }
.hotel-main { display: flex; flex-direction: column; gap: 4px; min-width: 0; }
.hotel-name { font-size: 15px; font-weight: 600; line-height: 1.4; }
.hotel-addr { font-size: 13px; color: var(--text-secondary); }
.hotel-desc {
  margin-top: 4px;
  font-size: 13px;
  color: var(--text-secondary);
  line-height: 1.6;
  max-width: 680px;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.hotel-fac { margin-top: 6px; font-size: 12px; color: var(--text-tertiary); }
.hotel-go {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding-top: 3px;
  font-size: 13px;
  color: var(--text-secondary);
  white-space: nowrap;
  transition: color 0.12s;
}
.hotel:hover .hotel-go { color: var(--text); }

@media (max-width: 960px) {
  .search { flex-wrap: wrap; }
  .seg, .seg--wide, .seg--narrow { flex: 1 1 45%; border-bottom: 1px solid var(--border); }
  .seg:first-child { border-radius: var(--radius-lg) 0 0 0; }
  .search-action { flex: 1 1 100%; padding: 10px; }
  .search-action .btn { width: 100%; }
}
@media (max-width: 640px) {
  .hotel { grid-template-columns: 1fr; gap: 6px; }
  .hotel-go { display: none; }
}
</style>
