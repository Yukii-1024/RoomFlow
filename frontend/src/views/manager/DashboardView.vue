<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { CalendarCheck, CalendarX2, DoorClosed, DoorOpen } from 'lucide-vue-next'
import { api, type Dashboard, type Occupancy } from '@/api'
import Button from '@/components/ui/Button.vue'
import Loading from '@/components/ui/Loading.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import { addDays, formatPercent, formatShort, today } from '@/utils/format'
import { reportError } from '@/utils/error'
import { useManagedHotels } from './useManagedHotels'

const props = defineProps<{ hotelId: string }>()
const hotelId = () => Number(props.hotelId)
const { hotel, loadHotels } = useManagedHotels(hotelId)

type Range = 'week' | 'month' | 'quarter'
const RANGE_LABEL: Record<Range, string> = { week: '近 7 天', month: '近 30 天', quarter: '近 90 天' }
const RANGE_DAYS: Record<Range, number> = { week: 7, month: 30, quarter: 90 }

const dash = ref<Dashboard | null>(null)
const occupancy = ref<Occupancy | null>(null)
const range = ref<Range>('week')
const loading = ref(true)

async function loadOccupancy() {
  const end = addDays(today(), 1)
  const start = addDays(end, -RANGE_DAYS[range.value])
  try {
    occupancy.value = await api.occupancy(hotelId(), start, end)
  } catch (e) {
    reportError(e, '加载入住率失败')
  }
}

async function load() {
  loading.value = true
  try {
    dash.value = await api.dashboard(hotelId())
    await loadOccupancy()
  } catch (e) {
    reportError(e, '加载概览失败')
  } finally {
    loading.value = false
  }
}

async function switchRange(r: Range) {
  if (r === range.value) return
  range.value = r
  await loadOccupancy()
}

const pct = (n: number) => `${(n / Math.max(1, dash.value?.total_rooms ?? 1)) * 100}%`

const roomsPath = computed(() => ({ name: 'manager-rooms', params: { hotelId: props.hotelId } }))

onMounted(async () => {
  await loadHotels()
  load()
})
</script>

<template>
  <div class="page">
    <div class="page-header">
      <div>
        <h1>{{ hotel?.name ?? '概览' }}</h1>
        <p class="desc">{{ formatShort(today()) }} · 客房 {{ dash?.total_rooms ?? '—' }} 间</p>
      </div>
    </div>

    <div v-if="loading"><Loading /></div>
    <EmptyState v-else-if="!dash || !occupancy" title="无法加载概览" description="请确认你有这家酒店的管理权限。" />

    <template v-else>
      <section class="metrics">
        <div class="metric">
          <span class="metric-label"><DoorOpen :size="14" />可运营</span>
          <span class="metric-value num">{{ dash.occupied_rooms + dash.available_rooms }}</span>
          <span class="metric-sub">已预订或入住 {{ dash.occupied_rooms }} · 空闲 {{ dash.available_rooms }}</span>
        </div>
        <div class="metric">
          <span class="metric-label"><DoorClosed :size="14" />不可用</span>
          <span class="metric-value num">{{ dash.unavailable_rooms }}</span>
          <span class="metric-sub">维修或停用</span>
        </div>
        <div class="metric">
          <span class="metric-label"><CalendarCheck :size="14" />今日入住</span>
          <span class="metric-value num">{{ dash.today_check_ins }}</span>
          <RouterLink :to="{ name: 'manager-bookings', params: { hotelId }, query: { status: 'confirmed' } }" class="metric-link">查看待入住订单</RouterLink>
        </div>
        <div class="metric">
          <span class="metric-label"><CalendarX2 :size="14" />今日退房</span>
          <span class="metric-value num">{{ dash.today_check_outs }}</span>
          <RouterLink :to="{ name: 'manager-bookings', params: { hotelId }, query: { status: 'checked_in' } }" class="metric-link">查看在住订单</RouterLink>
        </div>
      </section>

      <section class="panel">
        <div class="section-title">
          <h2>今日房态</h2>
          <RouterLink :to="roomsPath" class="text-sm">管理客房</RouterLink>
        </div>
        <div class="bar" role="img" :aria-label="`已预订或入住 ${dash.occupied_rooms}，空闲 ${dash.available_rooms}，不可用 ${dash.unavailable_rooms}`">
          <div class="bar-seg bar-seg--occupied" :style="{ width: pct(dash.occupied_rooms) }" />
          <div class="bar-seg bar-seg--available" :style="{ width: pct(dash.available_rooms) }" />
          <div class="bar-seg bar-seg--unavailable" :style="{ width: pct(dash.unavailable_rooms) }" />
        </div>
        <ul class="legend">
          <li><i class="dot dot--occupied" />已预订或入住 {{ dash.occupied_rooms }}</li>
          <li><i class="dot dot--available" />空闲 {{ dash.available_rooms }}</li>
          <li><i class="dot dot--unavailable" />不可用 {{ dash.unavailable_rooms }}</li>
        </ul>
        <p class="note">已预订或入住 = 日期覆盖今天的 confirmed / checked_in 订单数；不可用 = 维修或停用客房。</p>
      </section>

      <section class="panel">
        <div class="section-title">
          <h2>入住率</h2>
          <div class="row" style="gap: 4px">
            <Button v-for="r in (['week', 'month', 'quarter'] as Range[])" :key="r" size="sm" :variant="range === r ? 'primary' : 'ghost'" @click="switchRange(r)">
              {{ RANGE_LABEL[r] }}
            </Button>
          </div>
        </div>
        <div class="row" style="gap: 16px; align-items: baseline; margin-bottom: 16px">
          <span class="rate num">{{ formatPercent(occupancy.occupancy_rate, 1) }}</span>
          <span class="text-secondary text-sm num">{{ occupancy.start_date }} 至 {{ occupancy.end_date }}（不含）</span>
        </div>
        <dl class="dl">
          <div><dt>已售间夜</dt><dd class="num">{{ occupancy.room_nights_occupied }}</dd></div>
          <div><dt>可售间夜</dt><dd class="num">{{ occupancy.room_nights_available }}</dd></div>
          <div><dt>计入客房</dt><dd class="num">{{ occupancy.total_rooms }} 间</dd></div>
        </dl>
      </section>
    </template>
  </div>
</template>

<style scoped>
.metrics { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 16px; margin-bottom: 24px; }
.metric { display: flex; flex-direction: column; gap: 4px; padding: 16px; background: var(--surface); border: 1px solid var(--border); border-radius: var(--radius-lg); }
.metric-label { display: flex; align-items: center; gap: 6px; font-size: 13px; color: var(--text-secondary); }
.metric-value { font-size: 28px; font-weight: 600; line-height: 1.2; }
.metric-sub { font-size: 12px; color: var(--text-secondary); }
.metric-link { font-size: 12px; margin-top: 2px; }

.panel { padding: 20px; background: var(--surface); border: 1px solid var(--border); border-radius: var(--radius-lg); margin-bottom: 16px; }
.panel .section-title { margin-bottom: 16px; }

.bar { display: flex; height: 12px; border-radius: var(--radius-sm); overflow: hidden; background: var(--surface-muted); }
.bar-seg { transition: width 0.2s; }
.bar-seg--occupied { background: var(--accent); }
.bar-seg--available { background: var(--success); }
.bar-seg--unavailable { background: var(--text-tertiary); }

.legend { display: flex; flex-wrap: wrap; gap: 16px; list-style: none; margin: 12px 0 0; padding: 0; font-size: 13px; color: var(--text-secondary); }
.dot { display: inline-block; width: 8px; height: 8px; border-radius: 50%; margin-right: 6px; }
.dot--occupied { background: var(--accent); }
.dot--available { background: var(--success); }
.dot--unavailable { background: var(--text-tertiary); }
.note { margin-top: 8px; font-size: 12px; color: var(--text-tertiary); }

.rate { font-size: 32px; font-weight: 600; }

.dl { display: flex; gap: 32px; margin: 0; }
.dl div { display: flex; flex-direction: column; gap: 2px; }
.dl dt { font-size: 12px; color: var(--text-secondary); }
.dl dd { margin: 0; font-size: 15px; font-weight: 500; }
</style>
