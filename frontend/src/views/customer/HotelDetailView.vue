<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft, MapPin, Users } from 'lucide-vue-next'
import { ApiError, api, type Availability, type Hotel, type RoomType } from '@/api'
import Button from '@/components/ui/Button.vue'
import Loading from '@/components/ui/Loading.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import Tag from '@/components/ui/Tag.vue'
import Modal from '@/components/ui/Modal.vue'
import Input from '@/components/ui/Input.vue'
import Textarea from '@/components/ui/Textarea.vue'
import { addDays, formatMoney, formatShort, nightsBetween, today } from '@/utils/format'
import { AMENITY_LABELS, FACILITY_LABELS, FEATURE_LABELS, labelList } from '@/utils/status'
import { useAuth } from '@/stores/auth'
import { reportError } from '@/utils/error'
import { toast } from '@/components/ui/toast'

const props = defineProps<{ hotelId: string }>()
const route = useRoute()
const router = useRouter()
const auth = useAuth()

const hotelIdNum = computed(() => Number(props.hotelId))

// 日期来自首页 query；缺省明天入住、后天退房。
const checkIn = ref(typeof route.query.check_in === 'string' ? route.query.check_in : addDays(today(), 1))
const checkOut = ref(typeof route.query.check_out === 'string' ? route.query.check_out : addDays(today(), 2))
const guests = ref(typeof route.query.guests === 'string' ? Number(route.query.guests) || 2 : 2)

const hotel = ref<Hotel | null>(null)
const roomTypes = ref<RoomType[]>([])
const availability = ref<Availability | null>(null)
const loading = ref(true)
const availLoading = ref(false)

const nights = computed(() => availability.value?.nights ?? Math.max(1, nightsBetween(checkIn.value, checkOut.value)))
const availMap = computed(() => {
  const m = new Map<number, number>()
  for (const rt of availability.value?.room_types ?? []) m.set(rt.type_id, rt.available_count)
  return m
})
const visibleTypes = computed(() => roomTypes.value.filter((t) => availMap.value.has(t.id)))

const guestsOptions = [1, 2, 3, 4, 5, 6].map((n) => ({ value: n, label: `${n} 位` }))

function targetValue(e: Event): string {
  return (e.target as HTMLInputElement | HTMLSelectElement).value
}

async function loadHotel() {
  loading.value = true
  try {
    const [h, rt] = await Promise.all([api.getHotel(hotelIdNum.value), api.listRoomTypes(hotelIdNum.value)])
    hotel.value = h
    roomTypes.value = rt.items
  } catch (e) {
    reportError(e, '加载酒店失败')
  } finally {
    loading.value = false
  }
}

async function loadAvailability() {
  if (checkOut.value <= checkIn.value) return
  availLoading.value = true
  try {
    availability.value = await api.availability(hotelIdNum.value, {
      check_in: checkIn.value,
      check_out: checkOut.value,
      guests: guests.value,
    })
  } catch (e) {
    availability.value = null
    if (!(e instanceof ApiError && e.status === 400)) reportError(e, '查询可订状态失败')
  } finally {
    availLoading.value = false
  }
}

watch([checkIn, checkOut, guests], () => loadAvailability())
watch(checkIn, (v) => {
  if (v && checkOut.value <= v) checkOut.value = addDays(v, 1)
})

// ---- 下单 ----
const bookingOpen = ref(false)
const bookingType = ref<RoomType | null>(null)
const form = ref({ contact_name: '', contact_phone: '', special_requests: '' })
const submitting = ref(false)
const quoteTotal = computed(() => {
  const t = bookingType.value
  if (!t) return ''
  return (Number(t.base_price) * nightsBetween(checkIn.value, checkOut.value)).toFixed(2)
})

function openBooking(rt: RoomType) {
  if (!auth.isLoggedIn.value) {
    router.push({ name: 'login', query: { redirect: route.fullPath } })
    return
  }
  const u = auth.user.value
  bookingType.value = rt
  form.value = { contact_name: u?.name ?? '', contact_phone: u?.phone ?? '', special_requests: '' }
  bookingOpen.value = true
}

async function submitBooking() {
  if (!bookingType.value || submitting.value) return
  submitting.value = true
  try {
    const res = await api.createBooking({
      hotel_id: hotelIdNum.value,
      room_type_id: bookingType.value.id,
      check_in: checkIn.value,
      check_out: checkOut.value,
      guests: guests.value,
      ...form.value,
    })
    bookingOpen.value = false
    toast.success(`预订成功，订单号 ${res.booking_no}`)
    await router.push({ name: 'booking-detail', params: { bookingId: res.id } })
  } catch (e) {
    reportError(e, '预订失败')
    // 库存不足（409）时刷新可订列表
    if (e instanceof ApiError && e.status === 409) loadAvailability()
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await loadHotel()
  loadAvailability()
})
</script>

<template>
  <section class="page">
    <div v-if="loading"><Loading /></div>

    <template v-else-if="hotel">
      <RouterLink :to="{ name: 'home' }" class="back-link">
        <ArrowLeft :size="14" />
        返回酒店列表
      </RouterLink>

      <header class="hotel-head">
        <div class="grow">
          <h1>{{ hotel.name }}</h1>
          <p class="row text-secondary hotel-addr" style="gap: 6px">
            <MapPin :size="14" />
            {{ hotel.address || hotel.city }}
          </p>
          <p v-if="hotel.description" class="hotel-desc">{{ hotel.description }}</p>
          <ul v-if="hotel.facilities.length" class="chips">
            <li v-for="f in labelList(hotel.facilities, FACILITY_LABELS)" :key="f" class="chip">{{ f }}</li>
          </ul>
        </div>

        <div class="stay-box">
          <div class="stay-summary">
            <div class="row-between">
              <span class="text-secondary text-sm">入住</span>
              <strong class="num">{{ formatShort(checkIn) }}</strong>
            </div>
            <div class="row-between">
              <span class="text-secondary text-sm">退房</span>
              <strong class="num">{{ formatShort(checkOut) }}</strong>
            </div>
            <div class="row-between">
              <span class="text-secondary text-sm">共 {{ nights }} 晚 · {{ guests }} 位</span>
            </div>
          </div>
          <hr class="divider" />
          <div class="col" style="gap: 8px">
            <label class="mini-field">
              <span>入住日期</span>
              <input type="date" class="field-input" :min="today()" :value="checkIn" @input="checkIn = targetValue($event)" />
            </label>
            <label class="mini-field">
              <span>退房日期</span>
              <input type="date" class="field-input" :min="addDays(checkIn, 1)" :value="checkOut" @input="checkOut = targetValue($event)" />
            </label>
            <label class="mini-field">
              <span>人数</span>
              <select class="field-input" :value="guests" @change="guests = Number(targetValue($event))">
                <option v-for="g in guestsOptions" :key="g.value" :value="g.value">{{ g.label }}</option>
              </select>
            </label>
          </div>
        </div>
      </header>

      <div class="section-title">
        <h2>可预订房型</h2>
        <span class="text-xs text-tertiary">{{ formatShort(checkIn) }} → {{ formatShort(checkOut) }}</span>
      </div>

      <div v-if="availLoading"><Loading text="查询可订状态" /></div>
      <EmptyState v-else-if="!availability" title="无法查询可订房型" description="请检查日期，退房日期需晚于入住日期。" />
      <EmptyState v-else-if="visibleTypes.length === 0" title="所选日期没有可订房型" description="换个日期或减少人数试试。" />

      <div v-else class="room-types">
        <article v-for="rt in visibleTypes" :key="rt.id" class="rt">
          <div class="rt-main">
            <div class="row-between">
              <h3>{{ rt.name }}</h3>
              <span class="text-xs text-secondary">可订 {{ availMap.get(rt.id) }} 间</span>
            </div>
            <p v-if="rt.description" class="rt-desc">{{ rt.description }}</p>
            <div class="rt-meta">
              <span class="row" style="gap: 4px"><Users :size="13" />可住 {{ rt.max_guests }} 人</span>
              <span v-if="rt.area" class="num">{{ rt.area }} m²</span>
              <Tag v-for="f in labelList(rt.features, FEATURE_LABELS)" :key="f" tone="neutral">{{ f }}</Tag>
            </div>
            <ul v-if="rt.amenities.length" class="chips">
              <li v-for="a in labelList(rt.amenities, AMENITY_LABELS)" :key="a" class="chip">{{ a }}</li>
            </ul>
          </div>
          <div class="rt-side">
            <div class="price">
              <span class="price-num num">{{ formatMoney(rt.base_price) }}</span>
              <span class="text-xs text-secondary">/ 晚</span>
            </div>
            <span class="text-xs text-tertiary num">{{ nights }} 晚共 {{ formatMoney((Number(rt.base_price) * nights).toFixed(2)) }}</span>
            <Button variant="primary" block @click="openBooking(rt)">预订</Button>
          </div>
        </article>
      </div>
    </template>

    <Modal :open="bookingOpen" title="确认预订" width="440px" :close-on-backdrop="!submitting" @close="bookingOpen = false">
      <div v-if="bookingType" class="col" style="gap: 16px">
        <div class="summary">
          <div class="row-between"><span class="text-secondary">酒店</span><span>{{ hotel?.name }}</span></div>
          <div class="row-between"><span class="text-secondary">房型</span><span>{{ bookingType.name }}</span></div>
          <div class="row-between"><span class="text-secondary">日期</span><span class="num">{{ checkIn }} → {{ checkOut }} · {{ nights }} 晚</span></div>
          <div class="row-between"><span class="text-secondary">人数</span><span>{{ guests }} 位</span></div>
          <hr class="divider" />
          <div class="row-between"><span>总价</span><strong class="num">{{ formatMoney(quoteTotal) }}</strong></div>
        </div>
        <div class="col" style="gap: 12px">
          <Input v-model="form.contact_name" label="联系人" required :maxlength="100" />
          <Input v-model="form.contact_phone" label="联系电话" required :maxlength="32" />
          <Textarea v-model="form.special_requests" label="特殊要求（选填）" :rows="3" :maxlength="1000" placeholder="例如：希望远离电梯、高楼层" />
        </div>
      </div>
      <template #footer>
        <Button :disabled="submitting" @click="bookingOpen = false">取消</Button>
        <Button variant="primary" :disabled="submitting" @click="submitBooking">{{ submitting ? '提交中…' : '确认预订' }}</Button>
      </template>
    </Modal>
  </section>
</template>

<style scoped>
.back-link { display: inline-flex; align-items: center; gap: 4px; font-size: 13px; color: var(--text-secondary); margin-bottom: 16px; }
.back-link:hover { color: var(--text); text-decoration: none; }

.hotel-head { display: flex; gap: 32px; align-items: flex-start; margin-bottom: 32px; }
.hotel-addr { margin-top: 4px; }
.hotel-desc { margin-top: 12px; color: var(--text-secondary); line-height: 1.6; max-width: 640px; }
.chips { display: flex; flex-wrap: wrap; gap: 6px; list-style: none; margin: 12px 0 0; padding: 0; }
.chip { font-size: 12px; color: var(--text-secondary); background: var(--surface-muted); padding: 2px 8px; border-radius: var(--radius-sm); }

.stay-box {
  width: 280px;
  flex-shrink: 0;
  padding: 16px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.stay-summary { display: flex; flex-direction: column; gap: 6px; }

.mini-field { display: flex; flex-direction: column; gap: 4px; font-size: 12px; color: var(--text-secondary); }
.field-input {
  height: 32px;
  padding: 0 10px;
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-md);
  width: 100%;
  min-width: 0;
}
.field-input:focus { outline: none; border-color: var(--accent); box-shadow: 0 0 0 3px var(--accent-soft); }

.room-types { border-top: 1px solid var(--border); }
.rt { display: flex; gap: 24px; padding: 20px 0; border-bottom: 1px solid var(--border); }
.rt-main { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 8px; }
.rt-desc { color: var(--text-secondary); line-height: 1.5; max-width: 560px; }
.rt-meta { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; font-size: 13px; color: var(--text-secondary); }

.rt-side { width: 200px; flex-shrink: 0; display: flex; flex-direction: column; align-items: flex-end; gap: 6px; }
.rt-side .btn { margin-top: 4px; }
.price { display: flex; align-items: baseline; gap: 4px; }
.price-num { font-size: 20px; font-weight: 600; }

.summary { display: flex; flex-direction: column; gap: 8px; padding: 12px 14px; background: var(--surface-muted); border-radius: var(--radius-md); font-size: 13px; }

@media (max-width: 900px) {
  .hotel-head { flex-direction: column; }
  .stay-box { width: 100%; }
  .rt { flex-direction: column; }
  .rt-side { width: 100%; flex-direction: row; align-items: center; justify-content: flex-end; }
}
</style>
