<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { LogIn, LogOut, Search } from 'lucide-vue-next'
import { api, type Booking, type Room } from '@/api'
import Button from '@/components/ui/Button.vue'
import Select from '@/components/ui/Select.vue'
import Segmented from '@/components/ui/Segmented.vue'
import Table from '@/components/ui/Table.vue'
import Tag from '@/components/ui/Tag.vue'
import Modal from '@/components/ui/Modal.vue'
import Pagination from '@/components/ui/Pagination.vue'
import Loading from '@/components/ui/Loading.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import { formatDateTime, formatMoney, today } from '@/utils/format'
import { BOOKING_STATUS } from '@/utils/status'
import { reportError } from '@/utils/error'
import { toast } from '@/components/ui/toast'
import { useManagedHotels } from './useManagedHotels'

const props = defineProps<{ hotelId: string }>()
const hotelId = () => Number(props.hotelId)
const route = useRoute()
const router = useRouter()
const { hotel, loadHotels } = useManagedHotels(hotelId)

const statusCounts = ref<Record<string, number>>({})
const STATUS_OPTIONS = computed(() => [
  { value: '', label: '全部状态' },
  { value: 'confirmed', label: '已确认', count: statusCounts.value.confirmed ?? 0 },
  { value: 'checked_in', label: '已入住', count: statusCounts.value.checked_in ?? 0 },
  { value: 'checked_out', label: '已退房', count: statusCounts.value.checked_out ?? 0 },
  { value: 'cancelled', label: '已取消', count: statusCounts.value.cancelled ?? 0 },
])

const q = route.query
const status = ref<string>(typeof q.status === 'string' ? q.status : '')
const keyword = ref(typeof q.booking_no === 'string' ? q.booking_no : '')
const checkInFrom = ref(typeof q.check_in_from === 'string' ? q.check_in_from : '')
const checkInTo = ref(typeof q.check_in_to === 'string' ? q.check_in_to : '')
const checkOutFrom = ref(typeof q.check_out_from === 'string' ? q.check_out_from : '')
const checkOutTo = ref(typeof q.check_out_to === 'string' ? q.check_out_to : '')
const page = ref(1)
const pageSize = 20
const total = ref(0)
const bookings = ref<Booking[]>([])
const loading = ref(true)

async function load() {
  loading.value = true
  try {
    const res = await api.listManagedBookings({
      hotel_id: hotelId(),
      status: status.value || undefined,
      booking_no: keyword.value.trim() || undefined,
      check_in_from: checkInFrom.value || undefined,
      check_in_to: checkInTo.value || undefined,
      check_out_from: checkOutFrom.value || undefined,
      check_out_to: checkOutTo.value || undefined,
      page: page.value,
      page_size: pageSize,
    })
    bookings.value = res.items
    total.value = res.total
  } catch (e) {
    reportError(e, '加载订单失败')
  } finally {
    loading.value = false
  }
}

function syncQuery() {
  const query: Record<string, string> = {}
  if (status.value) query.status = status.value
  if (keyword.value.trim()) query.booking_no = keyword.value.trim()
  if (checkInFrom.value) query.check_in_from = checkInFrom.value
  if (checkInTo.value) query.check_in_to = checkInTo.value
  if (checkOutFrom.value) query.check_out_from = checkOutFrom.value
  if (checkOutTo.value) query.check_out_to = checkOutTo.value
  router.replace({ query })
}

async function loadCounts() {
  const statuses = ['confirmed', 'checked_in', 'checked_out', 'cancelled'] as const
  try {
    const results = await Promise.all(
      statuses.map((s) =>
        api.listManagedBookings({
          hotel_id: hotelId(),
          status: s,
          booking_no: keyword.value.trim() || undefined,
          check_in_from: checkInFrom.value || undefined,
          check_in_to: checkInTo.value || undefined,
          check_out_from: checkOutFrom.value || undefined,
          check_out_to: checkOutTo.value || undefined,
          page: 1,
          page_size: 1,
        }),
      ),
    )
    const counts: Record<string, number> = {}
    statuses.forEach((s, i) => { counts[s] = results[i].total })
    statusCounts.value = counts
  } catch {
    // 计数失败不打断列表
  }
}

function search() {
  page.value = 1
  syncQuery()
  load()
  void loadCounts()
}

function clearFilters() {
  keyword.value = ''
  checkInFrom.value = ''
  checkInTo.value = ''
  checkOutFrom.value = ''
  checkOutTo.value = ''
  search()
}

// ---- 导出 ----
const exporting = ref(false)

function csvCell(value: string | number): string {
  const raw = String(value ?? '')
  return /[",\n]/.test(raw) ? `"${raw.replace(/"/g, '""')}"` : raw
}

async function exportCSV() {
  if (exporting.value) return
  exporting.value = true
  try {
    const rows: Booking[] = []
    const pageSize = 100
    for (let pageNo = 1; ; pageNo++) {
      const res = await api.listManagedBookings({
        hotel_id: hotelId(),
        status: status.value || undefined,
        booking_no: keyword.value.trim() || undefined,
        check_in_from: checkInFrom.value || undefined,
        check_in_to: checkInTo.value || undefined,
        page: pageNo,
        page_size: pageSize,
      })
      rows.push(...res.items)
      if (res.items.length === 0 || rows.length >= res.total) break
    }
    const header = ['订单号', '酒店', '房型', '房间', '联系人', '电话', '入住', '退房', '晚数', '人数', '金额', '状态', '特殊要求', '创建时间']
    const lines = [
      header,
      ...rows.map((b) => [
        b.booking_no, b.hotel_name, b.room_type_name, b.room_no ?? '',
        b.contact_name, b.contact_phone, b.check_in, b.check_out,
        b.nights, b.guests, b.total_amount, BOOKING_STATUS[b.status].label,
        b.special_requests, b.created_at,
      ]),
    ].map((cols) => cols.map(csvCell).join(','))
    const blob = new Blob(['\uFEFF' + lines.join('\r\n')], { type: 'text/csv;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `订单_${hotel.value?.name ?? `酒店${hotelId()}`}_${today()}.csv`
    a.click()
    setTimeout(() => URL.revokeObjectURL(url), 1000)
    toast.success(`已导出 ${rows.length} 条订单`)
  } catch (e) {
    reportError(e, '导出失败')
  } finally {
    exporting.value = false
  }
}

watch(status, () => {
  page.value = 1
  // 同步到 URL，概览页的"查看全部"链接能保持筛选
  syncQuery()
  load()
})

function onPageChange(p: number) {
  page.value = p
  load()
}

// ---- 入住 ----
const checkInTarget = ref<Booking | null>(null)
const checkInRooms = ref<Room[]>([])
const checkInRoomId = ref<string>('')
const checkInBusy = ref(false)

const checkInRoomOptions = computed(() => [
  { value: '', label: '自动分配（按房号升序）' },
  ...checkInRooms.value.map((r) => ({ value: String(r.id), label: `${r.room_no} · ${r.room_type_name}` })),
])

const todayStr = today()
/** 入住日期已到或已过，且未取消且未入住，才显示"办理入住"。 */
function canCheckIn(b: Booking): boolean {
  return b.status === 'confirmed' && b.check_in <= todayStr
}

async function openCheckIn(b: Booking) {
  checkInTarget.value = b
  checkInRoomId.value = ''
  checkInOpen.value = true
  try {
    const res = await api.listRooms(hotelId())
    // 只列出该房型、可运营的房间；是否被占用由后端在提交时校验
    checkInRooms.value = res.items.filter((r) => r.room_type_id === b.room_type_id && r.status === 'active')
  } catch (e) {
    reportError(e, '加载客房失败')
  }
}

const checkInOpen = ref(false)

async function submitCheckIn() {
  if (!checkInTarget.value || checkInBusy.value) return
  checkInBusy.value = true
  try {
    const id = checkInRoomId.value ? Number(checkInRoomId.value) : undefined
    const updated = await api.checkIn(checkInTarget.value.id, id)
    toast.success(`已入住，分配 ${updated.room_no} 房`)
    checkInOpen.value = false
    await load()
  } catch (e) {
    reportError(e, '入住失败')
  } finally {
    checkInBusy.value = false
  }
}

// ---- 详情 ----
const detail = ref<Booking | null>(null)

// ---- 退房 ----
const checkOutTarget = ref<Booking | null>(null)
const checkOutBusy = ref(false)

async function submitCheckOut() {
  if (!checkOutTarget.value || checkOutBusy.value) return
  checkOutBusy.value = true
  try {
    await api.checkOut(checkOutTarget.value.id)
    toast.success(`${checkOutTarget.value.room_no} 房已退房`)
    checkOutTarget.value = null
    await load()
  } catch (e) {
    reportError(e, '退房失败')
  } finally {
    checkOutBusy.value = false
  }
}

onMounted(async () => {
  await loadHotels()
  load()
  void loadCounts()
})
</script>

<template>
  <div class="page">
    <div class="page-header">
      <div>
        <h1>订单</h1>
        <p class="desc">{{ hotel?.name }} · 共 {{ total }} 条</p>
      </div>
      <Button size="sm" :disabled="exporting" @click="exportCSV">{{ exporting ? '导出中…' : '导出 CSV' }}</Button>
    </div>

    <div class="toolbar">
      <Segmented v-model="status" :options="STATUS_OPTIONS" label="订单状态" />
      <div class="search">
        <form class="search-form" role="search" @submit.prevent="search">
          <input v-model="keyword" type="search" class="control search-no" placeholder="订单号" aria-label="按订单号查找" />
          <label class="date-range">
            <span class="text-xs text-tertiary">入住</span>
            <input v-model="checkInFrom" type="date" class="control date-input" aria-label="入住日期起" />
            <span class="text-xs text-tertiary">至</span>
            <input v-model="checkInTo" type="date" class="control date-input" :min="checkInFrom || undefined" aria-label="入住日期止" />
          </label>
          <label class="date-range">
            <span class="text-xs text-tertiary">退房</span>
            <input v-model="checkOutFrom" type="date" class="control date-input" aria-label="退房日期起" />
            <span class="text-xs text-tertiary">至</span>
            <input v-model="checkOutTo" type="date" class="control date-input" :min="checkOutFrom || undefined" aria-label="退房日期止" />
          </label>
          <Button type="submit">查询</Button>
          <button v-if="keyword || checkInFrom || checkInTo || checkOutFrom || checkOutTo" type="button" class="link-btn" @click="clearFilters">清除</button>
        </form>
        <span class="text-sm text-tertiary num">共 {{ total }} 条</span>
      </div>
    </div>

    <div v-if="loading"><Loading text="正在加载订单…" /></div>
    <EmptyState v-else-if="bookings.length === 0" :icon="Search" title="没有符合条件的订单" description="切换状态筛选，或等待新订单。" />

    <div v-else class="table-wrap">
      <Table>
        <template #head>
          <tr>
            <th>订单号</th>
            <th>房型 / 房间</th>
            <th>联系人</th>
            <th>入住</th>
            <th>退房</th>
            <th class="text-right">金额</th>
            <th>状态</th>
            <th class="text-right">操作</th>
          </tr>
        </template>
        <tr v-for="b in bookings" :key="b.id">
          <td>
            <button type="button" class="link-btn mono" @click="detail = b">{{ b.booking_no }}</button>
            <div class="cell-sub">{{ formatDateTime(b.created_at) }}</div>
          </td>
          <td>
            <div>{{ b.room_type_name }}</div>
            <div class="cell-sub">{{ b.room_no ? `${b.room_no} 房` : '未分配' }} · {{ b.guests }} 位</div>
          </td>
          <td>
            <div>{{ b.contact_name }}</div>
            <div class="cell-sub num">{{ b.contact_phone }}</div>
          </td>
          <td class="num">{{ b.check_in }}</td>
          <td class="num">{{ b.check_out }}</td>
          <td class="text-right num">{{ formatMoney(b.total_amount) }}</td>
          <td><Tag :tone="BOOKING_STATUS[b.status].tone" dot>{{ BOOKING_STATUS[b.status].label }}</Tag></td>
          <td class="text-right">
            <div class="row actions">
              <Button v-if="canCheckIn(b)" size="sm" variant="primary" @click="openCheckIn(b)"><LogIn :size="13" />办理入住</Button>
              <Button v-else-if="b.status === 'checked_in'" size="sm" @click="checkOutTarget = b"><LogOut :size="13" />办理退房</Button>
              <span v-else-if="b.status === 'confirmed'" class="text-xs text-tertiary">未到入住日</span>
            </div>
          </td>
        </tr>
      </Table>
    </div>
    <Pagination v-if="!loading" :page="page" :page-size="pageSize" :total="total" @change="onPageChange" />

    <!-- 详情 -->
    <Modal :open="!!detail" title="订单详情" width="440px" @close="detail = null">
      <dl v-if="detail" class="dl dl--compact">
        <dt>订单</dt><dd class="mono">{{ detail.booking_no }}</dd>
        <dt>状态</dt><dd><Tag :tone="BOOKING_STATUS[detail.status].tone" dot>{{ BOOKING_STATUS[detail.status].label }}</Tag></dd>
        <dt>客人</dt><dd>{{ detail.contact_name }} · {{ detail.contact_phone }}</dd>
        <dt>房型</dt><dd>{{ detail.room_type_name }}<template v-if="detail.room_no"> · {{ detail.room_no }} 房</template></dd>
        <dt>入住</dt><dd class="num">{{ detail.check_in }} → {{ detail.check_out }} · {{ detail.nights }} 晚</dd>
        <dt>人数</dt><dd>{{ detail.guests }} 位</dd>
        <dt>金额</dt><dd class="num">{{ formatMoney(detail.total_amount) }}</dd>
        <dt>特殊要求</dt><dd>{{ detail.special_requests || '—' }}</dd>
        <dt>创建</dt><dd class="num">{{ formatDateTime(detail.created_at) }}</dd>
        <template v-if="detail.checked_in_at"><dt>入住时间</dt><dd class="num">{{ formatDateTime(detail.checked_in_at) }}</dd></template>
        <template v-if="detail.checked_out_at"><dt>退房时间</dt><dd class="num">{{ formatDateTime(detail.checked_out_at) }}</dd></template>
        <template v-if="detail.cancelled_at"><dt>取消时间</dt><dd class="num">{{ formatDateTime(detail.cancelled_at) }}</dd></template>
      </dl>
      <template #footer>
        <Button @click="detail = null">关闭</Button>
      </template>
    </Modal>

    <!-- 入住 -->
    <Modal :open="checkInOpen" title="办理入住" width="440px" :close-on-backdrop="!checkInBusy" @close="checkInOpen = false">
      <div v-if="checkInTarget" class="col" style="gap: 16px">
        <dl class="dl dl--compact">
          <dt>订单</dt><dd class="mono">{{ checkInTarget.booking_no }}</dd>
          <dt>客人</dt><dd>{{ checkInTarget.contact_name }} · {{ checkInTarget.guests }} 位</dd>
          <dt>房型</dt><dd>{{ checkInTarget.room_type_name }}</dd>
          <dt>特殊要求</dt><dd>{{ checkInTarget.special_requests || '—' }}</dd>
        </dl>
        <Select v-model="checkInRoomId" label="分配房间" :options="checkInRoomOptions" />
        <p v-if="checkInRooms.length === 0" class="text-sm text-danger">该房型没有可运营的客房，请先在"客房"页添加或恢复。</p>
      </div>
      <template #footer>
        <Button :disabled="checkInBusy" @click="checkInOpen = false">取消</Button>
        <Button variant="primary" :disabled="checkInBusy || checkInRooms.length === 0" @click="submitCheckIn">{{ checkInBusy ? '处理中…' : '确认入住' }}</Button>
      </template>
    </Modal>

    <!-- 退房 -->
    <Modal :open="!!checkOutTarget" title="办理退房" width="400px" @close="checkOutTarget = null">
      <p v-if="checkOutTarget">
        确认 <strong>{{ checkOutTarget.room_no }} 房</strong>（{{ checkOutTarget.contact_name }}，{{ checkOutTarget.check_in }} 入住）退房？
      </p>
      <p class="text-secondary text-sm" style="margin-top: 8px">退房后房间状态由后续订单决定，可立即接待下一单。</p>
      <template #footer>
        <Button :disabled="checkOutBusy" @click="checkOutTarget = null">取消</Button>
        <Button variant="primary" :disabled="checkOutBusy" @click="submitCheckOut">{{ checkOutBusy ? '处理中…' : '确认退房' }}</Button>
      </template>
    </Modal>
  </div>
</template>

<style scoped>
.toolbar { margin-bottom: 16px; }
.search { display: flex; align-items: center; gap: 16px; }
.search-form { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; }
.search-no { width: 160px; }
.date-range { display: flex; align-items: center; gap: 4px; }
.date-input { width: 136px; padding: 0 6px; }
.link-btn { border: 0; padding: 0 4px; background: none; font-size: 13px; color: var(--accent-text); }
.link-btn:hover { text-decoration: underline; text-underline-offset: 3px; }
.actions { justify-content: flex-end; gap: 6px; }
</style>
