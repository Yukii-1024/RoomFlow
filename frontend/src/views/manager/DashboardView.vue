<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, type Booking, type Dashboard, type Occupancy } from '@/api'
import Button from '@/components/ui/Button.vue'
import Table from '@/components/ui/Table.vue'
import Tag from '@/components/ui/Tag.vue'
import Loading from '@/components/ui/Loading.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import { addDays, formatMoney, formatPercent, formatShort, today } from '@/utils/format'
import { BOOKING_STATUS } from '@/utils/status'
import { reportError } from '@/utils/error'
import { useManagedHotels } from './useManagedHotels'

const props = defineProps<{ hotelId: string }>()
const hotelId = () => Number(props.hotelId)
const { hotel, loadHotels } = useManagedHotels(hotelId)

type Range = 'week' | 'month' | 'quarter'
const RANGE_LABEL: Record<Range, string> = { week: '近 7 天', month: '近 30 天', quarter: '近 90 天' }
const RANGE_DAYS: Record<Range, number> = { week: 7, month: 30, quarter: 90 }
const RANGES: Range[] = ['week', 'month', 'quarter']

const route = useRoute()
const router = useRouter()

const dash = ref<Dashboard | null>(null)
const occupancy = ref<Occupancy | null>(null)
const range = ref<Range>(RANGES.includes(route.query.range as Range) ? (route.query.range as Range) : 'week')
const loading = ref(true)
const recent = ref<Booking[]>([])
const recentLoading = ref(false)
const arrivals = ref<Booking[]>([])
const departures = ref<Booking[]>([])
const arrivalsTotal = ref(0)
const departuresTotal = ref(0)

async function loadDashboard() {
  try {
    dash.value = await api.dashboard(hotelId())
  } catch (e) {
    reportError(e, '加载概览失败')
  }
}

async function loadOccupancy() {
  const end = addDays(today(), 1)
  const start = addDays(end, -RANGE_DAYS[range.value])
  try {
    occupancy.value = await api.occupancy(hotelId(), start, end)
  } catch (e) {
    reportError(e, '加载入住率失败')
  }
}

async function loadRecent() {
  recentLoading.value = true
  try {
    recent.value = (await api.listManagedBookings({ hotel_id: hotelId(), page: 1, page_size: 6 })).items
  } catch (e) {
    reportError(e, '加载最近订单失败')
  } finally {
    recentLoading.value = false
  }
}

async function loadArrivals() {
  const day = today()
  try {
    const res = await api.listManagedBookings({
      hotel_id: hotelId(),
      status: 'confirmed',
      check_in_from: day,
      check_in_to: day,
      page: 1,
      page_size: 6,
    })
    arrivals.value = res.items
    arrivalsTotal.value = res.total
  } catch (e) {
    reportError(e, '加载今日入住名单失败')
  }
}

async function loadDepartures() {
  const day = today()
  try {
    const res = await api.listManagedBookings({
      hotel_id: hotelId(),
      status: 'checked_in',
      check_out_from: day,
      check_out_to: day,
      page: 1,
      page_size: 6,
    })
    departures.value = res.items
    departuresTotal.value = res.total
  } catch (e) {
    reportError(e, '加载今日退房名单失败')
  }
}

async function load() {
  loading.value = true
  try {
    await Promise.all([loadDashboard(), loadOccupancy(), loadRecent(), loadArrivals(), loadDepartures()])
  } finally {
    loading.value = false
  }
}

async function switchRange(r: Range) {
  if (r === range.value) return
  range.value = r
  router.replace({ query: { ...route.query, range: r } })
  await loadOccupancy()
}

const pct = (n: number) => `${(n / Math.max(1, dash.value?.total_rooms ?? 1)) * 100}%`

const dailyMax = computed(() => {
  let max = 0
  for (const d of occupancy.value?.daily ?? []) max = Math.max(max, Number(d.revenue) || 0)
  return max
})

function dailyBarHeight(revenue: string) {
  const v = Number(revenue) || 0
  if (dailyMax.value <= 0 || v <= 0) return '1px'
  return `${Math.max(1, Math.round((v / dailyMax.value) * 64))}px`
}

const roomsPath = computed(() => ({ name: 'manager-rooms', params: { hotelId: props.hotelId } }))
const bookingsPath = computed(() => ({ name: 'manager-bookings', params: { hotelId: props.hotelId } }))

onMounted(async () => {
  await loadHotels()
  load()
})
</script>

<template>
  <div class="page">
    <div class="page-header">
      <div>
        <div class="row" style="gap: 10px">
          <h1>{{ hotel?.name ?? '概览' }}</h1>
          <Tag v-if="hotel" :tone="hotel.status === 'active' ? 'success' : 'neutral'" dot>
            {{ hotel.status === 'active' ? '已上架' : '未上架' }}
          </Tag>
        </div>
        <p class="desc">{{ formatShort(today()) }} · 客房 {{ dash?.total_rooms ?? '—' }} 间</p>
      </div>
    </div>

    <section v-if="hotel && hotel.status !== 'active'" class="onboarding">
      <div class="grow">
        <p class="onboarding-title">酒店未上架，顾客暂不可见</p>
        <p class="text-secondary text-sm">准备好房型、客房与酒店信息后，即可上架接受预订。</p>
      </div>
      <div class="row wrap onboarding-actions">
        <Button size="sm" :to="{ name: 'manager-room-types', params: { hotelId: props.hotelId } }">1. 添加 / 启用房型</Button>
        <Button size="sm" :to="roomsPath">2. 添加客房</Button>
        <Button size="sm" variant="primary" :to="{ name: 'manager-hotel', params: { hotelId: props.hotelId } }">3. 保存信息 / 上架</Button>
      </div>
    </section>

    <div v-if="loading"><Loading text="正在加载概览…" /></div>
    <EmptyState v-else-if="!dash || !occupancy" title="无法加载概览" description="请确认你有这家酒店的管理权限。" />

    <template v-else>
      <section class="stats">
        <div class="stat">
          <span class="stat-label">可运营客房</span>
          <span class="stat-value num">{{ dash.occupied_rooms + dash.available_rooms }}</span>
          <span class="stat-sub">已预订或入住 {{ dash.occupied_rooms }} · 空闲 {{ dash.available_rooms }}</span>
        </div>
        <div class="stat">
          <span class="stat-label">不可用</span>
          <span class="stat-value num">{{ dash.unavailable_rooms }}</span>
          <span class="stat-sub">维修或停用</span>
        </div>
        <div class="stat">
          <span class="stat-label">今日入住</span>
          <span class="stat-value num">{{ dash.today_check_ins }}</span>
          <RouterLink :to="{ name: 'manager-bookings', params: { hotelId: props.hotelId }, query: { status: 'confirmed' } }" class="stat-link">查看待入住订单</RouterLink>
        </div>
        <div class="stat">
          <span class="stat-label">今日退房</span>
          <span class="stat-value num">{{ dash.today_check_outs }}</span>
          <RouterLink :to="{ name: 'manager-bookings', params: { hotelId: props.hotelId }, query: { status: 'checked_in' } }" class="stat-link">查看在住订单</RouterLink>
        </div>
      </section>

      <div class="split">
        <section>
          <div class="section-title">
            <h2>待入住 <span class="section-count num">{{ arrivalsTotal }}</span></h2>
            <RouterLink :to="{ name: 'manager-bookings', params: { hotelId: props.hotelId }, query: { status: 'confirmed', check_in_from: today(), check_in_to: today() } }" class="text-sm">查看全部</RouterLink>
          </div>
          <p v-if="arrivals.length === 0" class="list-empty">今天没有待入住订单</p>
          <div v-else class="table-wrap">
            <Table>
              <template #head>
                <tr>
                  <th>订单号</th>
                  <th>客人</th>
                  <th>房型 / 房间</th>
                </tr>
              </template>
              <tr v-for="b in arrivals" :key="b.id">
                <td>
                  <RouterLink :to="{ name: 'manager-bookings', params: { hotelId: props.hotelId }, query: { booking_no: b.booking_no } }" class="mono">{{ b.booking_no }}</RouterLink>
                </td>
                <td>{{ b.contact_name }}</td>
                <td>
                  <div>{{ b.room_type_name }}</div>
                  <div class="cell-sub">{{ b.room_no ? `${b.room_no} 房` : '未分配' }}</div>
                </td>
              </tr>
            </Table>
          </div>
        </section>

        <section>
          <div class="section-title">
            <h2>待退房 <span class="section-count num">{{ departuresTotal }}</span></h2>
            <RouterLink :to="{ name: 'manager-bookings', params: { hotelId: props.hotelId }, query: { status: 'checked_in', check_out_from: today(), check_out_to: today() } }" class="text-sm">查看全部</RouterLink>
          </div>
          <p v-if="departures.length === 0" class="list-empty">今天没有待退房订单</p>
          <div v-else class="table-wrap">
            <Table>
              <template #head>
                <tr>
                  <th>订单号</th>
                  <th>客人</th>
                  <th>房型 / 房间</th>
                </tr>
              </template>
              <tr v-for="b in departures" :key="b.id">
                <td>
                  <RouterLink :to="{ name: 'manager-bookings', params: { hotelId: props.hotelId }, query: { booking_no: b.booking_no } }" class="mono">{{ b.booking_no }}</RouterLink>
                </td>
                <td>{{ b.contact_name }}</td>
                <td>
                  <div>{{ b.room_type_name }}</div>
                  <div class="cell-sub">{{ b.room_no ? `${b.room_no} 房` : '未分配' }}</div>
                </td>
              </tr>
            </Table>
          </div>
        </section>
      </div>

      <section class="block">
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

      <section class="block">
        <div class="section-title">
          <h2>运营汇总</h2>
          <div class="seg-actions">
            <Button v-for="r in (['week', 'month', 'quarter'] as Range[])" :key="r" size="sm" :variant="range === r ? 'primary' : 'ghost'" @click="switchRange(r)">
              {{ RANGE_LABEL[r] }}
            </Button>
          </div>
        </div>
        <div class="rate-row">
          <span class="rate num">{{ formatPercent(occupancy.occupancy_rate, 1) }}</span>
          <span class="text-secondary text-sm num">{{ occupancy.start_date }} 至 {{ occupancy.end_date }}（不含）</span>
        </div>
        <div class="revenue-row">
          <span class="revenue num">{{ formatMoney(occupancy.revenue_total) }}</span>
          <span class="text-secondary text-sm">按间夜分摊，不含已取消订单</span>
        </div>
        <dl class="facts">
          <div><dt>订单数</dt><dd class="num">{{ occupancy.order_count }}</dd></div>
          <div><dt>已售间夜</dt><dd class="num">{{ occupancy.room_nights_occupied }}</dd></div>
          <div><dt>可售间夜</dt><dd class="num">{{ occupancy.room_nights_available }}</dd></div>
          <div><dt>ADR</dt><dd class="num">{{ formatMoney(occupancy.adr) }}</dd></div>
          <div><dt>RevPAR</dt><dd class="num">{{ formatMoney(occupancy.revpar) }}</dd></div>
          <div><dt>计入客房</dt><dd class="num">{{ occupancy.total_rooms }} 间</dd></div>
        </dl>
        <div class="daily-chart" role="img" aria-label="每日营收">
          <div v-for="d in occupancy.daily" :key="d.date" class="daily-bar" :title="`${d.date} · ${formatMoney(d.revenue)}`">
            <i :style="{ height: dailyBarHeight(d.revenue) }" />
          </div>
        </div>
      </section>

      <section class="block">
        <div class="section-title">
          <h2>最近订单</h2>
          <RouterLink :to="bookingsPath" class="text-sm">查看全部订单</RouterLink>
        </div>
        <div v-if="recentLoading"><Loading text="加载订单…" :size="14" /></div>
        <EmptyState v-else-if="recent.length === 0" title="暂无订单" description="顾客下单后会显示在这里。" />
        <div v-else class="table-wrap">
          <Table>
            <template #head>
              <tr>
                <th>订单号</th>
                <th>房型 / 房间</th>
                <th>联系人</th>
                <th>入住 / 退房</th>
                <th>状态</th>
                <th class="text-right">金额</th>
              </tr>
            </template>
            <tr v-for="b in recent" :key="b.id">
              <td class="mono">{{ b.booking_no }}</td>
              <td>
                <div>{{ b.room_type_name }}</div>
                <div class="cell-sub">{{ b.room_no ? `${b.room_no} 房` : '未分配' }} · {{ b.guests }} 位</div>
              </td>
              <td>
                <div>{{ b.contact_name }}</div>
                <div class="cell-sub num">{{ b.contact_phone }}</div>
              </td>
              <td class="num">{{ b.check_in }} → {{ b.check_out }}</td>
              <td><Tag :tone="BOOKING_STATUS[b.status].tone" dot>{{ BOOKING_STATUS[b.status].label }}</Tag></td>
              <td class="text-right num">{{ formatMoney(b.total_amount) }}</td>
            </tr>
          </Table>
        </div>
      </section>
    </template>
  </div>
</template>

<style scoped>
.onboarding {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  flex-wrap: wrap;
  padding: 14px 16px;
  margin-bottom: 20px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
}
.onboarding-title { font-size: 13px; font-weight: 600; }
.onboarding-actions { gap: 8px; }

/* 关键数字：一行，细线分隔，不套卡片 */
.stats {
  display: flex;
  flex-wrap: wrap;
  border-top: 1px solid var(--border);
  border-bottom: 1px solid var(--border);
  margin-bottom: 24px;
}
.stat {
  flex: 1 1 180px;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 16px 24px;
}
.stat:first-child { padding-left: 0; }
.stat:last-child { padding-right: 0; }
.stat + .stat { border-left: 1px solid var(--border); }
.stat-label { font-size: 12px; color: var(--text-secondary); }
.stat-value { font-size: 28px; font-weight: 600; line-height: 1.2; }
.stat-sub { font-size: 12px; color: var(--text-tertiary); }
.stat-link { font-size: 12px; margin-top: 2px; }

.split {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 32px;
  margin-bottom: 8px;
}
.split > section { min-width: 0; }

.section-count { font-size: 13px; font-weight: 500; color: var(--text-secondary); }
.list-empty {
  padding: 24px 16px;
  text-align: center;
  font-size: 13px;
  color: var(--text-secondary);
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
}

.bar {
  display: flex;
  height: 10px;
  border-radius: var(--radius-sm);
  overflow: hidden;
  background: var(--surface-muted);
}
.bar-seg { transition: width 0.2s; }
.bar-seg--occupied { background: var(--accent); }
.bar-seg--available { background: var(--border-strong); }
.bar-seg--unavailable { background: var(--warning); }

.legend { display: flex; flex-wrap: wrap; gap: 4px 16px; list-style: none; margin: 12px 0 0; padding: 0; font-size: 13px; color: var(--text-secondary); }
.dot { display: inline-block; width: 8px; height: 8px; border-radius: 50%; margin-right: 6px; }
.dot--occupied { background: var(--accent); }
.dot--available { background: var(--border-strong); }
.dot--unavailable { background: var(--warning); }
.note { margin-top: 8px; font-size: 12px; color: var(--text-tertiary); }

.block { margin-top: 12px; padding-top: 24px; }
.seg-actions { display: flex; gap: 4px; }

.rate-row { display: flex; align-items: baseline; gap: 16px; margin-bottom: 16px; }
.rate { font-size: 28px; font-weight: 600; line-height: 1.2; }

.revenue-row { display: flex; align-items: baseline; gap: 16px; margin-bottom: 16px; }
.revenue { font-size: 28px; font-weight: 600; line-height: 1.2; }

.facts { display: flex; flex-wrap: wrap; gap: 12px 48px; margin: 0; }
.facts div { display: flex; flex-direction: column; gap: 2px; }
.facts dt { font-size: 12px; color: var(--text-secondary); }
.facts dd { margin: 0; font-size: 15px; font-weight: 500; }

.daily-chart { display: flex; align-items: flex-end; gap: 1px; height: 64px; margin-top: 20px; }
.daily-bar { flex: 1 1 0; min-width: 2px; display: flex; align-items: flex-end; height: 100%; }
.daily-bar i { display: block; width: 100%; background: var(--accent); border-radius: 1px 1px 0 0; }

@media (max-width: 900px) {
  .split { grid-template-columns: 1fr; gap: 24px; }
}
@media (max-width: 640px) {
  .stat { flex-basis: 50%; padding: 12px 16px; }
  .stat:first-child { padding-left: 0; }
  .stat + .stat { border-left: 0; }
  .stats { border-bottom: 0; }
  .stat { border-bottom: 1px solid var(--border); }
}
</style>
