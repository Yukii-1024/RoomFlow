<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { CalendarX2 } from 'lucide-vue-next'
import { api, type Booking } from '@/api'
import Table from '@/components/ui/Table.vue'
import Tag from '@/components/ui/Tag.vue'
import Button from '@/components/ui/Button.vue'
import Pagination from '@/components/ui/Pagination.vue'
import Loading from '@/components/ui/Loading.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import Modal from '@/components/ui/Modal.vue'
import Segmented from '@/components/ui/Segmented.vue'
import { formatMoney, today } from '@/utils/format'
import { BOOKING_STATUS } from '@/utils/status'
import { reportError } from '@/utils/error'
import { toast } from '@/components/ui/toast'

const STATUS_OPTIONS = [
  { value: '', label: '全部' },
  { value: 'confirmed', label: '已确认' },
  { value: 'checked_in', label: '已入住' },
  { value: 'checked_out', label: '已退房' },
  { value: 'cancelled', label: '已取消' },
]

const status = ref('')
const bookings = ref<Booking[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const loading = ref(true)

const cancelTarget = ref<Booking | null>(null)
const cancelling = ref(false)

async function load() {
  loading.value = true
  try {
    const res = await api.listMyBookings({ status: status.value || undefined, page: page.value, page_size: pageSize })
    bookings.value = res.items
    total.value = res.total
  } catch (e) {
    reportError(e, '加载预订失败')
  } finally {
    loading.value = false
  }
}

async function confirmCancel() {
  if (!cancelTarget.value || cancelling.value) return
  cancelling.value = true
  try {
    await api.cancelBooking(cancelTarget.value.id)
    toast.success('预订已取消')
    cancelTarget.value = null
    await load()
  } catch (e) {
    reportError(e, '取消失败')
  } finally {
    cancelling.value = false
  }
}

function onPageChange(p: number) {
  page.value = p
  load()
}

watch(status, () => {
  page.value = 1
  load()
})

onMounted(load)
</script>

<template>
  <section class="page">
    <div class="page-header">
      <div>
        <h1>我的预订</h1>
        <p class="desc">查看本人预订，已确认的订单可以取消。</p>
      </div>
      <Button variant="primary" size="sm" to="/">查找酒店</Button>
    </div>

    <div class="toolbar">
      <Segmented v-model="status" :options="STATUS_OPTIONS" label="订单状态" />
      <span class="text-sm text-secondary">共 <span class="num">{{ total }}</span> 条预订</span>
    </div>

    <div v-if="loading"><Loading /></div>
    <EmptyState
      v-else-if="bookings.length === 0"
      :title="status ? '没有该状态的预订' : '还没有预订'"
      :description="status ? '换一个状态试试。' : '选择日期和房型，完成第一次预订。'"
      :icon="CalendarX2"
    >
      <Button v-if="status" size="sm" @click="status = ''">查看全部</Button>
      <Button v-else variant="primary" size="sm" to="/">去找酒店</Button>
    </EmptyState>

    <template v-else>

      <div class="table-wrap">
        <Table>
          <template #head>
            <tr>
              <th>订单号</th>
              <th>酒店 / 房型</th>
              <th>入住</th>
              <th>退房</th>
              <th class="text-right">金额</th>
              <th>状态</th>
              <th class="text-right">操作</th>
            </tr>
          </template>
          <tr v-for="b in bookings" :key="b.id">
            <td>
              <RouterLink :to="{ name: 'booking-detail', params: { bookingId: b.id } }" class="mono">{{ b.booking_no }}</RouterLink>
            </td>
            <td>
              <div class="cell-main">{{ b.hotel_name }}</div>
              <div class="cell-sub">{{ b.room_type_name }}<template v-if="b.room_no"> · {{ b.room_no }} 房</template> · {{ b.guests }} 位</div>
            </td>
            <td class="num">{{ b.check_in }}</td>
            <td class="num">{{ b.check_out }}</td>
            <td class="num text-right">{{ formatMoney(b.total_amount) }}</td>
            <td><Tag :tone="BOOKING_STATUS[b.status].tone" dot>{{ BOOKING_STATUS[b.status].label }}</Tag></td>
            <td>
              <div class="actions">
                <Button variant="ghost" size="sm" :to="{ name: 'booking-detail', params: { bookingId: b.id } }">详情</Button>
                <Button v-if="b.status === 'confirmed' && b.check_in > today()" variant="danger" size="sm" @click="cancelTarget = b">取消</Button>
                <span v-else-if="b.status === 'confirmed'" class="text-xs text-tertiary">入住当天不可取消</span>
              </div>
            </td>
          </tr>
        </Table>
      </div>
      <Pagination :page="page" :page-size="pageSize" :total="total" @change="onPageChange" />
    </template>

    <Modal :open="!!cancelTarget" title="取消预订" width="400px" @close="cancelTarget = null">
      <p>确认取消订单 <strong class="mono">{{ cancelTarget?.booking_no }}</strong>？</p>
      <p class="cancel-note">{{ cancelTarget?.hotel_name }} · {{ cancelTarget?.check_in }} 至 {{ cancelTarget?.check_out }}。取消后库存会立即释放，此操作不可撤销。</p>
      <template #footer>
        <Button :disabled="cancelling" @click="cancelTarget = null">再想想</Button>
        <Button variant="danger" :disabled="cancelling" @click="confirmCancel">{{ cancelling ? '处理中…' : '确认取消' }}</Button>
      </template>
    </Modal>
  </section>
</template>

<style scoped>
.actions { display: flex; justify-content: flex-end; gap: 4px; }
.cancel-note { margin-top: 8px; font-size: 13px; color: var(--text-secondary); line-height: 1.6; }
</style>
