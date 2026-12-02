<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft, MapPin, Users } from 'lucide-vue-next'
import { ApiError, api, type Availability, type Hotel, type QuoteRequest, type RoomType } from '@/api'
import Button from '@/components/ui/Button.vue'
import Loading from '@/components/ui/Loading.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import BookingConfirmation from '@/components/BookingConfirmation.vue'
import { addDays, formatMoney, formatShort, nightsBetween, today } from '@/utils/format'
import { AMENITY_LABELS, FACILITY_LABELS, FEATURE_LABELS, labelList } from '@/utils/status'
import { useAuth } from '@/stores/auth'
import { reportError } from '@/utils/error'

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

/** 按当前晚数估算房型总价；最终以下单窗口的实时报价为准。 */
function totalPrice(basePrice: string): number {
  return Number(basePrice) * nights.value
}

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
const bookingType = ref<RoomType | null>(null)
const bookingRequest = computed<QuoteRequest | null>(() => bookingType.value ? {
  hotel_id: Number(props.hotelId), room_type_id: bookingType.value.id,
  check_in: checkIn.value, check_out: checkOut.value, guests: guests.value,
} : null)

function openBooking(rt: RoomType) {
  if (!auth.isLoggedIn.value) {
    void router.push({ name: 'login', query: { redirect: route.fullPath } })
    return
  }
  bookingType.value = rt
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
          <p class="hotel-addr row">
            <MapPin :size="14" />
            {{ hotel.address || hotel.city }}
          </p>
          <p v-if="hotel.description" class="hotel-desc">{{ hotel.description }}</p>
          <ul v-if="hotel.facilities.length" class="inline-list hotel-fac">
            <li v-for="f in labelList(hotel.facilities, FACILITY_LABELS)" :key="f">{{ f }}</li>
          </ul>
        </div>

        <aside class="stay-box">
          <div class="stay-summary">
            <div class="row-between">
              <span class="text-sm text-secondary">入住</span>
              <span class="num">{{ formatShort(checkIn) }}</span>
            </div>
            <div class="row-between">
              <span class="text-sm text-secondary">退房</span>
              <span class="num">{{ formatShort(checkOut) }}</span>
            </div>
            <div class="row-between">
              <span class="text-sm text-secondary">共 {{ nights }} 晚 · {{ guests }} 位</span>
            </div>
          </div>
          <hr class="divider" />
          <div class="stay-fields">
            <label class="field">
              <span class="field-label">入住日期</span>
              <input type="date" class="control" :min="today()" :value="checkIn" @input="checkIn = targetValue($event)" />
            </label>
            <label class="field">
              <span class="field-label">退房日期</span>
              <input type="date" class="control" :min="addDays(checkIn, 1)" :value="checkOut" @input="checkOut = targetValue($event)" />
            </label>
            <label class="field">
              <span class="field-label">人数</span>
              <select class="control" :value="guests" @change="guests = Number(targetValue($event))">
                <option v-for="g in guestsOptions" :key="g.value" :value="g.value">{{ g.label }}</option>
              </select>
            </label>
          </div>
        </aside>
      </header>

      <div class="section-title rooms-title">
        <h2>可预订房型</h2>
        <span class="text-xs text-tertiary num">{{ formatShort(checkIn) }} → {{ formatShort(checkOut) }}</span>
      </div>

      <div v-if="availLoading"><Loading text="查询可订状态" /></div>
      <EmptyState v-else-if="!availability" title="无法查询可订房型" description="请检查日期，退房日期需晚于入住日期。" />
      <EmptyState v-else-if="visibleTypes.length === 0" title="所选日期没有可订房型" description="换个日期或减少人数试试。" />

      <template v-else>
        <div class="rooms">
          <div class="rooms-head" aria-hidden="true">
            <span>房型</span>
            <span>可订</span>
            <span class="text-right">每晚</span>
            <span></span>
          </div>

          <article v-for="rt in visibleTypes" :key="rt.id" class="room">
            <div class="room-main">
              <h3>{{ rt.name }}</h3>
              <p v-if="rt.description" class="room-desc">{{ rt.description }}</p>
              <div class="room-meta">
                <span class="row room-guests"><Users :size="13" />可住 {{ rt.max_guests }} 人</span>
                <span v-if="rt.area" class="num">{{ rt.area }} m²</span>
                <span v-if="rt.features.length" class="room-features">{{ labelList(rt.features, FEATURE_LABELS).join(' / ') }}</span>
              </div>
              <ul v-if="rt.amenities.length" class="inline-list room-amenities">
                <li v-for="a in labelList(rt.amenities, AMENITY_LABELS)" :key="a">{{ a }}</li>
              </ul>
            </div>
            <div class="room-avail">
              <span class="num">{{ availMap.get(rt.id) }}</span>
              <span class="text-xs text-tertiary"> 间</span>
            </div>
            <div class="room-price">
              <div class="price">
                <span class="price-num num">{{ formatMoney(rt.base_price) }}</span>
                <span class="text-xs text-secondary">/ 晚</span>
              </div>
              <div class="text-xs text-tertiary num">{{ nights }} 晚 · 共 {{ formatMoney(totalPrice(rt.base_price)) }}</div>
            </div>
            <div class="room-action">
              <Button variant="primary" size="sm" @click="openBooking(rt)">预订</Button>
            </div>
          </article>
        </div>
        <p class="room-note text-xs text-tertiary">总价以确认窗口实时报价为准。</p>
      </template>
    </template>

    <BookingConfirmation :request="bookingRequest" @close="bookingType = null" @booked="loadAvailability" />
  </section>
</template>

<style scoped>
.hotel-head { display: flex; gap: 40px; align-items: flex-start; margin-bottom: 8px; }
.hotel-addr { margin-top: 6px; color: var(--text-secondary); font-size: 13px; gap: 6px; }
.hotel-desc { margin-top: 12px; color: var(--text-secondary); line-height: 1.6; max-width: 680px; }
.hotel-fac { margin-top: 12px; }

.stay-box {
  width: 300px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: 18px 20px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
}
.stay-summary { display: flex; flex-direction: column; gap: 6px; font-size: 13px; }
.stay-summary .num { color: var(--text); }
.stay-fields { display: flex; flex-direction: column; gap: 10px; }

.rooms-title { margin-top: 28px; }
.rooms { border-top: 1px solid var(--border); }
.rooms-head {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 72px 112px 84px;
  gap: 20px;
  padding: 8px 0;
  font-size: 12px;
  color: var(--text-tertiary);
  border-bottom: 1px solid var(--border);
}
.room {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 72px 112px 84px;
  gap: 20px;
  align-items: start;
  padding: 18px 0;
  border-bottom: 1px solid var(--border);
}
.room-main { min-width: 0; display: flex; flex-direction: column; gap: 6px; }
.room-desc { color: var(--text-secondary); font-size: 13px; line-height: 1.55; max-width: 600px; }
.room-meta { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 12px; font-size: 12px; color: var(--text-secondary); }
.room-guests { gap: 4px; }
.room-features { color: var(--text-tertiary); }
.room-amenities { margin-top: 2px; font-size: 12px; }

.room-avail { padding-top: 1px; font-size: 13px; color: var(--text-secondary); white-space: nowrap; }
.room-avail .num { color: var(--text); font-weight: 500; }
.room-price { padding-top: 1px; text-align: right; }
.price { display: flex; align-items: baseline; justify-content: flex-end; gap: 4px; }
.price-num { font-size: 17px; font-weight: 600; }
.room-action { display: flex; justify-content: flex-end; padding-top: 2px; }
.room-note { margin-top: 10px; }

@media (max-width: 900px) {
  .hotel-head { flex-direction: column; gap: 20px; }
  .stay-box { width: 100%; }
  .rooms-head { display: none; }
  .room { grid-template-columns: 1fr auto auto; gap: 10px 20px; }
  .room-main { grid-column: 1 / -1; }
  .room-avail { grid-column: 1; }
  .room-price { grid-column: 2; }
  .room-action { grid-column: 3; }
}
</style>
