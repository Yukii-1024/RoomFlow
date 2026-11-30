import { ref } from 'vue'
import { api, type Hotel } from '@/api'
import { reportError } from '@/utils/error'

/**
 * 管理端页面共用：加载当前管理者负责的酒店列表，并挑出路由指定的那一家。
 * 用 /manager/hotels 而非 /hotels/{id}，因为后者只返回已上架酒店。
 */
export function useManagedHotels(hotelId: () => number) {
  const hotels = ref<Hotel[]>([])
  const hotel = ref<Hotel | null>(null)

  async function loadHotels(): Promise<Hotel[]> {
    try {
      hotels.value = (await api.listManagedHotels()).items
    } catch (e) {
      reportError(e, '加载酒店失败')
      hotels.value = []
    }
    hotel.value = hotels.value.find((h) => h.id === hotelId()) ?? null
    return hotels.value
  }

  return { hotels, hotel, loadHotels }
}
