<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, type Booking, type RoomDayState, type RoomStatusDay, type RoomStatusMatrix, type RoomStatusRow } from '@/api'
import Button from '@/components/ui/Button.vue'
import Loading from '@/components/ui/Loading.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import Modal from '@/components/ui/Modal.vue'
import Tag from '@/components/ui/Tag.vue'
import { addDays, formatMoney, nightsBetween, parseDate, today } from '@/utils/format'
import { BOOKING_STATUS, ROOM_STATUS } from '@/utils/status'
import { reportError } from '@/utils/error'
import { useManagedHotels } from './useManagedHotels'

const props = defineProps<{ hotelId: string }>()
const hotelId = () => Number(props.hotelId)
const { hotel, loadHotels } = useManagedHotels(hotelId)

const STATE_LABEL: Record<RoomDayState, string> = {
  free: '空闲',
  booked: '已订',
  checked_in: '在住',
  maintenance: '维修',
  inactive: '停用',
}

const STATE_CLASS: Record<RoomDayState, string> = {
  free: 'day--free',
  booked: 'day--booked',
  checked_in: 'day--checked-in',
  maintenance: 'day--maintenance',
  inactive: 'day--inactive',
}

const WEEKDAYS = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']

const route = useRoute()
const router = useRouter()

const DATE_RE = /^\d{4}-\d{2}-\d{2}$/
function queryDate(key: string, fallback: string): string {
  const v = route.query[key]
  return typeof v === 'string' && DATE_RE.test(v) ? v : fallback
}

const start = ref(queryDate('start_date', today()))
const end = ref(queryDate('end_date', addDays(today(), 7)))
const matrix = ref<RoomStatusMatrix | null>(null)
const loading = ref(false)
const failed = ref(false)
const roomTypeFilter = ref('')
let generation = 0

type MatrixRow = RoomStatusRow & { byDate: Map<string, RoomStatusDay> }

const roomTypeOptions = computed(() => {
  const names = new Set((matrix.value?.rooms ?? []).map((room) => room.room_type_name))
  return [...names].sort()
})

const rows = computed<MatrixRow[]>(() =>
  (matrix.value?.rooms ?? [])
    .filter((room) => !roomTypeFilter.value || room.room_type_name === roomTypeFilter.value)
    .map((room) => ({
      ...room,
      byDate: new Map(room.days.map((day) => [day.date, day])),
    })),
)

const nights = computed(() => nightsBetween(start.value, end.value))
const isRange = (n: number) => nights.value === n && start.value < end.value

function weekday(date: string): string {
  const d = parseDate(date)
  return Number.isNaN(d.getTime()) ? '' : WEEKDAYS[d.getDay()]
}

/** "2026-12-02" → "12/02" */
function monthDay(date: string): string {
  const d = parseDate(date)
  if (Number.isNaN(d.getTime())) return date
  return `${String(d.getMonth() + 1).padStart(2, '0')}/${String(d.getDate()).padStart(2, '0')}`
}

function cellTitle(date: string, day?: RoomStatusDay): string {
  const head = `${date} ${day ? STATE_LABEL[day.state] : '空闲'}`
  if (!day || (day.state !== 'booked' && day.state !== 'checked_in')) return head
  const parts = [day.booking_no, day.contact_name].filter(Boolean)
  return parts.length > 0 ? `${head} · ${parts.join(' · ')}` : head
}

async function selectNights(n: number) {
  end.value = addDays(start.value, n)
  await load()
}

async function load() {
  const request = ++generation
  if (!(start.value < end.value)) {
    matrix.value = null
    failed.value = true
    return
  }
  router.replace({ query: { start_date: start.value, end_date: end.value } })
  loading.value = true
  try {
    const result = await api.roomStatusMatrix(hotelId(), start.value, end.value)
    if (request !== generation) return
    matrix.value = result
    failed.value = false
  } catch (e) {
    if (request !== generation) return
    matrix.value = null
    failed.value = true
    reportError(e, '加载房态失败')
  } finally {
    if (request === generation) loading.value = false
  }
}

const detail = ref<Booking | null>(null)
const detailOpen = ref(false)
const detailLoading = ref(false)

function isOrdered(day?: RoomStatusDay): boolean {
  return day?.state === 'booked' || day?.state === 'checked_in'
}

async function openDay(day?: RoomStatusDay) {
  if (!day?.booking_id) return
  detailOpen.value = true
  detailLoading.value = true
  detail.value = null
  try {
    detail.value = await api.getBooking(day.booking_id)
  } catch (e) {
    reportError(e, '加载订单失败')
    detailOpen.value = false
  } finally {
    detailLoading.value = false
  }
}

const roomsPath = computed(() => ({ name: 'manager-rooms', params: { hotelId: props.hotelId } }))
const bookingsPath = computed(() => ({
  name: 'manager-bookings',
  params: { hotelId: props.hotelId },
  query: { status: 'confirmed' },
}))

watch(() => props.hotelId, load)

onMounted(async () => {
  await loadHotels()
  await load()
})
</script>

<template>
  <div class="page">
    <div class="page-header">
      <div>
        <h1>房态矩阵</h1>
        <p class="desc">
          {{ hotel?.name ?? '当前酒店' }} · 每间客房按日期展示空闲、已订、在住、维修与停用
        </p>
      </div>
      <div class="range">
        <input v-model="start" type="date" class="control date-input" aria-label="开始日期" :max="addDays(end, -1)" @change="load" />
        <span class="range-sep">至</span>
        <input v-model="end" type="date" class="control date-input" aria-label="结束日期" :min="addDays(start, 1)" @change="load" />
        <div class="quick">
          <Button size="sm" :variant="isRange(7) ? 'primary' : 'ghost'" @click="selectNights(7)">7 晚</Button>
          <Button size="sm" :variant="isRange(14) ? 'primary' : 'ghost'" @click="selectNights(14)">14 晚</Button>
        </div>
      </div>
    </div>

    <div class="matrix-tools">
      <ul class="legend">
        <li><i class="dot dot--free" />空闲</li>
        <li><i class="dot dot--booked" />已订</li>
        <li><i class="dot dot--checked-in" />在住</li>
        <li><i class="dot dot--maintenance" />维修</li>
        <li><i class="dot dot--inactive" />停用</li>
      </ul>
      <label class="type-filter">
        <span class="text-xs text-tertiary">房型</span>
        <select v-model="roomTypeFilter" class="control type-select" aria-label="按房型筛选">
          <option value="">全部房型</option>
          <option v-for="name in roomTypeOptions" :key="name" :value="name">{{ name }}</option>
        </select>
      </label>
    </div>

    <div v-if="matrix && matrix.unassigned_bookings > 0" class="notice">
      <span>{{ matrix.unassigned_bookings }} 个已确认订单尚未分配房间，暂不出现在矩阵中。</span>
      <RouterLink :to="bookingsPath" class="text-sm">去分配房间</RouterLink>
    </div>

    <div v-if="loading && !matrix"><Loading text="正在加载房态…" /></div>
    <EmptyState v-else-if="failed" title="无法加载房态" description="请确认日期区间有效，并确认你有这家酒店的管理权限。">
      <Button variant="secondary" size="sm" @click="load">重试</Button>
    </EmptyState>
    <EmptyState v-else-if="matrix && matrix.rooms.length === 0" title="还没有客房" description="添加客房后，这里会按房间与日期展示房态。">
      <Button variant="primary" size="sm" :to="roomsPath">去添加客房</Button>
    </EmptyState>

    <div v-else-if="matrix" class="table-wrap">
      <table class="matrix">
        <thead>
          <tr>
            <th class="room-col">房间</th>
            <th v-for="date in matrix.dates" :key="date" class="day-head">
              <span class="dow">{{ weekday(date) }}</span>
              <span class="dom">{{ monthDay(date) }}</span>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="room in rows" :key="room.id">
            <td class="room-col">
              <div class="room-no">{{ room.room_no }}</div>
              <div class="cell-sub">{{ room.room_type_name }}</div>
              <div class="cell-sub room-state">{{ ROOM_STATUS[room.status].label }}</div>
            </td>
            <td
              v-for="date in matrix.dates"
              :key="date"
              class="day"
              :class="[STATE_CLASS[room.byDate.get(date)?.state ?? 'free'], { 'day--link': isOrdered(room.byDate.get(date)) }]"
              :title="cellTitle(date, room.byDate.get(date))"
              :role="isOrdered(room.byDate.get(date)) ? 'button' : undefined"
              :tabindex="isOrdered(room.byDate.get(date)) ? 0 : undefined"
              @click="openDay(room.byDate.get(date))"
              @keydown.enter="openDay(room.byDate.get(date))"
            >
              {{ STATE_LABEL[room.byDate.get(date)?.state ?? 'free'] }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <Modal :open="detailOpen" title="订单摘要" width="440px" @close="detailOpen = false">
      <div v-if="detailLoading"><Loading text="加载订单…" :size="14" /></div>
      <dl v-else-if="detail" class="dl dl--compact">
        <dt>订单</dt><dd class="mono">{{ detail.booking_no }}</dd>
        <dt>状态</dt><dd><Tag :tone="BOOKING_STATUS[detail.status].tone" dot>{{ BOOKING_STATUS[detail.status].label }}</Tag></dd>
        <dt>客人</dt><dd>{{ detail.contact_name }}<span class="text-secondary"> · {{ detail.contact_phone }}</span></dd>
        <dt>房型</dt><dd>{{ detail.room_type_name }}<template v-if="detail.room_no"> · {{ detail.room_no }} 房</template></dd>
        <dt>入住</dt><dd class="num">{{ detail.check_in }} → {{ detail.check_out }} · {{ detail.nights }} 晚</dd>
        <dt>人数</dt><dd>{{ detail.guests }} 位</dd>
        <dt>金额</dt><dd class="num">{{ formatMoney(detail.total_amount) }}</dd>
        <dt>特殊要求</dt><dd>{{ detail.special_requests || '—' }}</dd>
      </dl>
      <template #footer>
        <Button @click="detailOpen = false">关闭</Button>
        <Button variant="primary" :to="{ name: 'manager-bookings', params: { hotelId: props.hotelId }, query: detail ? { booking_no: detail.booking_no } : {} }">去订单页</Button>
      </template>
    </Modal>
  </div>
</template>

<style scoped>
.range { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.date-input { width: 140px; padding: 0 8px; }
.range-sep { font-size: 13px; color: var(--text-tertiary); }
.quick { display: flex; gap: 2px; }

.matrix-tools {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
  margin-bottom: 16px;
}
.legend {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 16px;
  list-style: none;
  margin: 0;
  padding: 0;
  font-size: 13px;
  color: var(--text-secondary);
}
.type-filter { display: flex; align-items: center; gap: 6px; }
.type-select { width: 176px; padding: 0 8px; }
.dot { display: inline-block; width: 8px; height: 8px; border-radius: 2px; margin-right: 6px; }
.dot--free { border: 1px solid var(--border-strong); }
.dot--booked { background: var(--accent-soft); border: 1px solid var(--accent); }
.dot--checked-in { background: var(--success-soft); border: 1px solid var(--success); }
.dot--maintenance { background: var(--warning-soft); border: 1px solid var(--warning); }
.dot--inactive { background: var(--surface-muted); border: 1px solid var(--border-strong); }

.notice {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
  padding: 10px 14px;
  margin-bottom: 16px;
  font-size: 13px;
  color: var(--warning);
  background: var(--warning-soft);
  border-radius: var(--radius-md);
}

.matrix {
  width: max-content;
  min-width: 100%;
  border-collapse: separate;
  border-spacing: 0;
  font-size: 14px;
}
.matrix th,
.matrix td {
  border-bottom: 1px solid var(--border);
  white-space: nowrap;
}
.matrix tbody tr:last-child td { border-bottom: 0; }

.matrix th {
  height: 44px;
  padding: 0 6px;
  font-size: 12px;
  font-weight: 500;
  color: var(--text-tertiary);
  text-align: center;
  vertical-align: middle;
}

.room-col {
  position: sticky;
  left: 0;
  z-index: 1;
  width: 176px;
  min-width: 176px;
  max-width: 176px;
  padding: 8px 14px !important;
  text-align: left !important;
  background: var(--surface);
  border-right: 1px solid var(--border);
  white-space: normal !important;
}
thead .room-col { z-index: 2; background: var(--surface); }

.room-no { font-weight: 600; font-size: 14px; }
.room-state { color: var(--text-tertiary); }

.day-head {
  width: 44px;
  min-width: 44px;
  padding: 0 2px !important;
  line-height: 1.25;
}
.dow { display: block; font-size: 11px; }
.dom { display: block; font-size: 12px; color: var(--text-secondary); font-variant-numeric: tabular-nums; }

.day {
  width: 44px;
  min-width: 44px;
  height: 40px;
  padding: 0 2px;
  text-align: center;
  font-size: 12px;
  color: var(--text-secondary);
  background: transparent;
}
.day--link:hover { box-shadow: inset 0 0 0 1px var(--accent); }
.day--booked { background: var(--accent-soft); color: var(--accent-text); }
.day--checked-in { background: var(--success-soft); color: var(--success); }
.day--maintenance { background: var(--warning-soft); color: var(--warning); }
.day--inactive { background: var(--surface-muted); color: var(--text-tertiary); }

@media (max-width: 720px) {
  .page-header { align-items: flex-start; flex-direction: column; }
  .room-col { width: 132px; min-width: 132px; max-width: 132px; }
}
</style>
