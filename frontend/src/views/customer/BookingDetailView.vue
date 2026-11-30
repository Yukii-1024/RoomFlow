<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { ArrowLeft } from 'lucide-vue-next'
import { api, type Booking } from '@/api'
import Button from '@/components/ui/Button.vue'
import Tag from '@/components/ui/Tag.vue'
import Loading from '@/components/ui/Loading.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import { formatDateTime, formatMoney } from '@/utils/format'
import { BOOKING_STATUS } from '@/utils/status'
import { reportError } from '@/utils/error'
import { toast } from '@/components/ui/toast'

const route = useRoute()
const booking = ref<Booking | null>(null)
const loading = ref(true)
const cancelling = ref(false)

const id = computed(() => Number(route.params.bookingId))
const canCancel = computed(() => booking.value?.status === 'confirmed')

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
      <RouterLink to="/bookings"><Button variant="secondary" size="sm">返回我的预订</Button></RouterLink>
    </EmptyState>

    <template v-else>
      <RouterLink to="/bookings" class="back-link">
        <ArrowLeft :size="14" />
        我的预订
      </RouterLink>

      <div class="page-header">
        <div>
          <div class="row" style="gap: 12px">
            <h1 class="mono">{{ booking.booking_no }}</h1>
            <Tag :tone="BOOKING_STATUS[booking.status].tone" dot>{{ BOOKING_STATUS[booking.status].label }}</Tag>
          </div>
          <p class="desc">创建于 {{ formatDateTime(booking.created_at) }}</p>
        </div>
        <Button v-if="canCancel" variant="danger" :disabled="cancelling" @click="cancel">取消预订</Button>
      </div>

      <div class="detail">
        <section class="detail-section">
          <h3>住宿信息</h3>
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

        <section class="detail-section">
          <h3>联系人</h3>
          <dl class="dl">
            <dt>姓名</dt>
            <dd>{{ booking.contact_name }}</dd>
            <dt>电话</dt>
            <dd class="num">{{ booking.contact_phone }}</dd>
            <dt>特殊要求</dt>
            <dd>{{ booking.special_requests || '—' }}</dd>
          </dl>
        </section>

        <section class="detail-section">
          <h3>费用</h3>
          <dl class="dl">
            <dt>房费</dt>
            <dd class="num">{{ formatMoney(booking.total_amount) }} <span class="text-secondary text-xs">({{ booking.nights }} 晚)</span></dd>
            <dt>总价</dt>
            <dd class="num"><strong>{{ formatMoney(booking.total_amount) }}</strong></dd>
          </dl>
        </section>

        <section v-if="booking.checked_in_at || booking.cancelled_at" class="detail-section">
          <h3>时间线</h3>
          <dl class="dl">
            <template v-if="booking.checked_in_at"><dt>入住</dt><dd class="num">{{ formatDateTime(booking.checked_in_at) }}</dd></template>
            <template v-if="booking.checked_out_at"><dt>退房</dt><dd class="num">{{ formatDateTime(booking.checked_out_at) }}</dd></template>
            <template v-if="booking.cancelled_at"><dt>取消</dt><dd class="num">{{ formatDateTime(booking.cancelled_at) }}</dd></template>
          </dl>
        </section>
      </div>
    </template>
  </section>
</template>

<style scoped>
.back-link { display: inline-flex; align-items: center; gap: 4px; font-size: 13px; color: var(--text-secondary); margin-bottom: 16px; }
.back-link:hover { color: var(--text); text-decoration: none; }

.detail { display: grid; grid-template-columns: repeat(auto-fit, minmax(280px, 1fr)); gap: 24px 40px; }
.detail-section h3 { margin-bottom: 12px; padding-bottom: 8px; border-bottom: 1px solid var(--border); }

.dl { display: grid; grid-template-columns: 80px 1fr; gap: 10px 16px; margin: 0; font-size: 14px; }
.dl dt { color: var(--text-secondary); }
.dl dd { margin: 0; }
</style>
