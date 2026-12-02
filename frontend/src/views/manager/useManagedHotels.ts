import { computed, inject, onScopeDispose, provide, ref, watch, type InjectionKey, type Ref } from 'vue'
import { api, type Hotel } from '@/api'
import { useAuth } from '@/stores/auth'
import { reportError } from '@/utils/error'

interface ManagedHotels {
  hotels: Ref<Hotel[]>
  loading: Ref<boolean>
  failed: Ref<boolean>
  loadHotels: () => Promise<Hotel[]>
  updateHotel: (hotel: Hotel) => void
}

const managedHotelsKey: InjectionKey<ManagedHotels> = Symbol('managedHotels')

/** 管理布局提供唯一列表；账号变化立即清空，旧请求不得写回新账号。 */
export function useManagedHotels(hotelId: () => number) {
  let state = inject(managedHotelsKey, null)
  if (!state) {
    const auth = useAuth()
    const hotels = ref<Hotel[]>([])
    const loading = ref(false)
    const failed = ref(false)
    let loaded = false
    let generation = 0
    let pending: Promise<Hotel[]> | null = null

    function loadHotels(): Promise<Hotel[]> {
      if (loaded) return Promise.resolve(hotels.value)
      if (pending) return pending
      if (!auth.user.value) return Promise.resolve([])
      const requestGeneration = generation
      loading.value = true
      failed.value = false
      pending = (async () => {
        try {
          const result = await api.listManagedHotels()
          if (requestGeneration === generation) {
            hotels.value = result.items
            loaded = true
          }
        } catch (e) {
          if (requestGeneration === generation) {
            hotels.value = []
            failed.value = true
            reportError(e, '加载酒店失败')
          }
        } finally {
          if (requestGeneration === generation) {
            loading.value = false
            pending = null
          }
        }
        return requestGeneration === generation ? hotels.value : []
      })()
      return pending
    }

    function updateHotel(hotel: Hotel) {
      const index = hotels.value.findIndex((h) => h.id === hotel.id)
      if (index === -1) hotels.value.push(hotel)
      else hotels.value[index] = hotel
    }

    state = { hotels, loading, failed, loadHotels, updateHotel }
    provide(managedHotelsKey, state)
    watch(() => auth.user.value?.id, () => {
      generation++
      hotels.value = []
      loaded = false
      pending = null
      loading.value = false
      failed.value = false
      void loadHotels()
    }, { immediate: true, flush: 'sync' })
  }
  const shared = state
  const hotel = computed(() => shared.hotels.value.find((h) => h.id === hotelId()) ?? null)
  const auth = useAuth()
  const ownerId = auth.user.value?.id
  let active = true
  onScopeDispose(() => { active = false })
  function updateHotel(updated: Hotel) {
    if (active && ownerId === auth.user.value?.id) shared.updateHotel(updated)
  }
  return { ...shared, hotel, updateHotel }
}
