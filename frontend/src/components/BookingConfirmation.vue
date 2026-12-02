<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { ApiError, api, type QuoteRequest, type StayOption } from '@/api'
import { useAuth } from '@/stores/auth'
import { formatMoney } from '@/utils/format'
import { errorMessage } from '@/utils/error'
import { toast } from './ui/toast'
import Modal from './ui/Modal.vue'
import Button from './ui/Button.vue'
import Input from './ui/Input.vue'
import Textarea from './ui/Textarea.vue'
import Loading from './ui/Loading.vue'

const props = defineProps<{ request: QuoteRequest | null }>()
const emit = defineEmits<{ close: []; booked: [id: number] }>()
const auth = useAuth()
const router = useRouter()
const draft = ref<StayOption | null>(null)
const loading = ref(false)
const submitting = ref(false)
const error = ref('')
const uncertain = ref(false)
const form = ref({ contact_name: '', contact_phone: '', special_requests: '' })
let generation = 0
let controller: AbortController | null = null
const canSubmit = computed(() => !!draft.value && !loading.value && !submitting.value && !uncertain.value
  && !!form.value.contact_name.trim() && !!form.value.contact_phone.trim())

async function loadDraft() {
  controller?.abort()
  const current = ++generation
  draft.value = null
  error.value = ''
  if (!props.request || !auth.hasRole('customer')) {
    loading.value = false
    return
  }
  controller = new AbortController()
  const signal = controller.signal
  loading.value = true
  try {
    const result = await api.agentDraft(props.request, signal)
    if (current === generation) draft.value = result
  } catch (e) {
    if (current === generation && !signal.aborted) error.value = errorMessage(e, '无法获取实时库存和报价')
  } finally {
    if (current === generation) loading.value = false
  }
}

watch([() => props.request, () => auth.user.value?.id], () => {
  form.value = { contact_name: auth.user.value?.name ?? '', contact_phone: auth.user.value?.phone ?? '', special_requests: '' }
  uncertain.value = false
  void loadDraft()
}, { immediate: true, deep: true })

onBeforeUnmount(() => { generation++; controller?.abort() })

async function confirm() {
  if (!canSubmit.value || !draft.value) return
  const selected = draft.value
  const userID = auth.user.value?.id
  submitting.value = true
  error.value = ''
  try {
    // Only this explicit human action can call the ordinary booking endpoint.
    const result = await api.createBooking({
      hotel_id: selected.hotel_id, room_type_id: selected.room_type_id,
      check_in: selected.check_in, check_out: selected.check_out, guests: selected.guests,
      expected_total_amount: selected.quote.total,
      contact_name: form.value.contact_name.trim(), contact_phone: form.value.contact_phone.trim(),
      special_requests: form.value.special_requests.trim(),
    })
    if (auth.user.value?.id !== userID) return
    toast.success(`预订成功，订单号 ${result.booking_no}`)
    emit('booked', result.id)
    emit('close')
    await router.push({ name: 'booking-detail', params: { bookingId: result.id } })
  } catch (e) {
    if (auth.user.value?.id !== userID) return
    if (e instanceof ApiError && e.status === 409) {
      draft.value = null
      error.value = `${e.message}。请重新获取报价，核对后再次确认。`
    } else if (!(e instanceof ApiError) || e.status === 0 || e.status >= 500) {
      uncertain.value = true
      error.value = '未能确认提交结果，请先查看「我的预订」，避免重复下单。'
    } else {
      error.value = errorMessage(e, '预订失败')
    }
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <Modal :open="request !== null" title="核对并确认预订" width="480px" :close-on-backdrop="!submitting" @close="!submitting && emit('close')">
    <div class="col" style="gap: 16px">
      <p class="text-sm text-secondary">当前是待确认草稿，尚未创建订单、未锁定库存。点击确认预订后才正式下单；本项目尚未接入支付。</p>
      <Loading v-if="loading" text="核对实时库存与报价" />
      <p v-if="error" class="booking-error" role="alert">{{ error }}</p>
      <template v-if="draft">
        <dl class="booking-summary">
          <dt>酒店</dt><dd>{{ draft.hotel_name }}</dd>
          <dt>房型</dt><dd>{{ draft.room_type_name }}</dd>
          <dt>入住</dt><dd>{{ draft.check_in }}</dd>
          <dt>退房</dt><dd>{{ draft.check_out }} · {{ draft.quote.nights }} 晚</dd>
          <dt>人数</dt><dd>{{ draft.guests }} 位</dd>
          <dt>可订</dt><dd>{{ draft.available_count }} 间</dd>
          <dt>总价</dt><dd><strong>{{ formatMoney(draft.quote.total) }} {{ draft.quote.currency }}</strong></dd>
        </dl>
        <Input v-model="form.contact_name" label="联系人" required :maxlength="100" :disabled="submitting" />
        <Input v-model="form.contact_phone" label="联系电话" required :maxlength="32" :disabled="submitting" />
        <Textarea v-model="form.special_requests" label="特殊要求（选填）" :maxlength="1000" :rows="2" :disabled="submitting" />
      </template>
      <RouterLink v-if="uncertain" :to="{ name: 'bookings' }" @click="emit('close')">先查看我的预订</RouterLink>
      <Button v-else-if="!draft && !loading && auth.hasRole('customer')" @click="loadDraft">重新获取报价</Button>
    </div>
    <template #footer>
      <Button :disabled="submitting" @click="emit('close')">返回</Button>
      <Button variant="primary" :disabled="!canSubmit" @click="confirm">{{ submitting ? '提交中…' : '确认预订' }}</Button>
    </template>
  </Modal>
</template>

<style scoped>
.booking-summary {
  display: grid;
  grid-template-columns: 64px 1fr;
  gap: 8px 16px;
  margin: 0;
  padding: 14px 16px;
  background: var(--surface-hover);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  font-size: 13px;
}
.booking-summary dt { color: var(--text-secondary); }
.booking-summary dd { margin: 0; text-align: right; font-variant-numeric: tabular-nums; }
.booking-summary dt:last-of-type,
.booking-summary dd:last-of-type { padding-top: 8px; border-top: 1px solid var(--border); }
.booking-summary dd:last-of-type strong { font-size: 16px; }
.booking-error {
  padding: 8px 12px;
  border-radius: var(--radius-md);
  background: var(--danger-soft);
  color: var(--danger);
  font-size: 13px;
}
</style>
