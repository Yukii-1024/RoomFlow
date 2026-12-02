<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft } from 'lucide-vue-next'
import { api, type Booking } from '@/api'
import Button from '@/components/ui/Button.vue'
import Tag from '@/components/ui/Tag.vue'
import Loading from '@/components/ui/Loading.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import { addDays, formatDateTime, formatMoney, today } from '@/utils/format'
import { BOOKING_STATUS } from '@/utils/status'
import { reportError } from '@/utils/error'
import { toast } from '@/components/ui/toast'

const route = useRoute()
const router = useRouter()
const booking = ref<Booking | null>(null)
const loading = ref(true)
const cancelling = ref(false)

const id = computed(() => Number(route.params.bookingId))
const canCancel = computed(() => booking.value?.status === 'confirmed' && booking.value.check_in > today())

async function load() {
  loading.value = true
  try {
    booking.value = await api.getBooking(id.value)
  } catch (e) {
    reportError(e, '加载订单失败')
  } finally {
    loading.value = false
  }
}

/** 按原订单的晚数与人数再次查询：原入住日已过则从明天开始。 */
function rebook() {
  const b = booking.value
  if (!b) return
  const start = b.check_in > today() ? b.check_in : addDays(today(), 1)
  const end = addDays(start, b.nights)
  router.push({
    name: 'hotel-detail',
    params: { hotelId: b.hotel_id },
    query: { check_in: start, check_out: end, guests: b.guests },
  })
}

async function cancel() {
  if (!booking.value || cancelling.value) return
  if (!confirm(`确认取消订单 ${booking.value.booking_no}？此操作不可撤销。`)) return
  cancelling.value = true
  try {
    booking.value = await api.cancelBooking(booking.value.id)
    toast.success('预订已取消')
  } catch (e) {
    reportError(e, '取消失败')
  } finally {
    cancelling.value = false
  }
}

onMounted(load)
</script>

<template>
  <section class="page">
    <div v-if="loading"><Loading /></div>
    <EmptyState v-else-if="!booking" title="订单不存在" description="可能已被删除，或你没有查看权限。">
      <Button variant="secondary" size="sm" to="/bookings">返回我的预订</Button>
    </EmptyState>

    <template v-else>
      <RouterLink to="/bookings" class="back-link">
        <ArrowLeft :size="14" />
        我的预订
      </RouterLink>

      <div class="page-header">
        <div>
          <div class="title-row">
            <h1 class="mono">{{ booking.booking_no }}</h1>
            <Tag :tone="BOOKING_STATUS[booking.status].tone" dot>{{ BOOKING_STATUS[booking.status].label }}</Tag>
          </div>
          <p class="desc">创建于 {{ formatDateTime(booking.created_at) }}</p>
        </div>
        <div class="row">
          <Button variant="secondary" @click="rebook">再次预订</Button>
          <Button v-if="canCancel" variant="danger" :disabled="cancelling" @click="cancel">取消预订</Button>
          <span v-else-if="booking.status === 'confirmed'" class="text-xs text-tertiary">入住当天及之后不可取消</span>
        </div>
      </div>

      <div class="detail-grid">
        <div class="detail-main">
          <section class="block">
            <h2 class="block-title">住宿信息</h2>
            <dl class="dl">
              <dt>酒店</dt>
              <dd>{{ booking.hotel_name }}</dd>
              <dt>房型</dt>
              <dd>{{ booking.room_type_name }}</dd>
              <dt>房间</dt>
              <dd>{{ booking.room_no ? `${booking.room_no} 房` : '入住时分配' }}</dd>
              <dt>入住</dt>
              <dd class="num">{{ booking.check_in }}</dd>
              <dt>退房</dt>
              <dd class="num">{{ booking.check_out }} · 共 {{ booking.nights }} 晚</dd>
              <dt>人数</dt>
              <dd>{{ booking.guests }} 位</dd>
            </dl>
          </section>

          <section class="block">
            <h2 class="block-title">联系人</h2>
            <dl class="dl">
              <dt>姓名</dt>
              <dd>{{ booking.contact_name }}</dd>
              <dt>电话</dt>
              <dd class="num">{{ booking.contact_phone }}</dd>
              <dt>特殊要求</dt>
              <dd>{{ booking.special_requests || '—' }}</dd>
            </dl>
          </section>

          <section v-if="booking.checked_in_at || booking.cancelled_at" class="block">
            <h2 class="block-title">时间线</h2>
            <dl class="dl">
              <template v-if="booking.checked_in_at"><dt>入住</dt><dd class="num">{{ formatDateTime(booking.checked_in_at) }}</dd></template>
              <template v-if="booking.checked_out_at"><dt>退房</dt><dd class="num">{{ formatDateTime(booking.checked_out_at) }}</dd></template>
              <template v-if="booking.cancelled_at"><dt>取消</dt><dd class="num">{{ formatDateTime(booking.cancelled_at) }}</dd></template>
            </dl>
          </section>
        </div>

        <aside class="detail-side">
          <section class="block">
            <h2 class="block-title">费用</h2>
            <dl class="dl dl--compact">
              <dt>房费</dt>
              <dd class="num">{{ formatMoney(booking.total_amount) }} <span class="text-secondary text-xs">({{ booking.nights }} 晚)</span></dd>
              <dt>总价</dt>
              <dd class="num total-value">{{ formatMoney(booking.total_amount) }}</dd>
            </dl>
          </section>
        </aside>
      </div>
    </template>
  </section>
</template>

<style scoped>
.title-row { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }

.detail-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 240px;
  gap: 40px;
  max-width: 980px;
}
.detail-main .block { padding: 20px 0; }
.detail-main .block:first-child { padding-top: 4px; }

.detail-side { border-left: 1px solid var(--border); padding-left: 24px; }
.detail-side .block { padding-top: 4px; }

.total-value { font-size: 18px; font-weight: 600; line-height: 1.35; }

@media (max-width: 760px) {
  .detail-grid { grid-template-columns: 1fr; gap: 8px; }
  .detail-side { border-left: 0; padding-left: 0; }
  .detail-side .block { padding-top: 20px; border-top: 1px solid var(--border); }
}
</style>
