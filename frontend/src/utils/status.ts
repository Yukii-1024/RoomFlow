import type { BookingStatus, HotelStatus, RoomStatus, RoomTypeStatus } from '@/api'
export type TagTone = 'neutral' | 'success' | 'warning' | 'danger' | 'info'

export interface StatusMeta {
  label: string
  tone: TagTone
}

export const BOOKING_STATUS: Record<BookingStatus, StatusMeta> = {
  confirmed: { label: '已确认', tone: 'info' },
  checked_in: { label: '已入住', tone: 'success' },
  checked_out: { label: '已退房', tone: 'neutral' },
  cancelled: { label: '已取消', tone: 'danger' },
}

export const ROOM_STATUS: Record<RoomStatus, StatusMeta> = {
  active: { label: '可运营', tone: 'success' },
  maintenance: { label: '维修中', tone: 'warning' },
  inactive: { label: '停用', tone: 'neutral' },
}

export const HOTEL_STATUS: Record<HotelStatus, StatusMeta> = {
  active: { label: '已上架', tone: 'success' },
  inactive: { label: '未上架', tone: 'neutral' },
}

export const ROOM_TYPE_STATUS: Record<RoomTypeStatus, StatusMeta> = {
  active: { label: '启用', tone: 'success' },
  inactive: { label: '停用', tone: 'neutral' },
}

/** 房型特征 / 客房特征的可读标签。后端存的是 snake_case 枚举。 */
export const FEATURE_LABELS: Record<string, string> = {
  city_view: '城景',
  lake_view: '湖景',
  garden_view: '园景',
  near_elevator: '近电梯',
  high_floor: '高层',
  quiet_floor: '安静楼层',
  low_floor: '低层',
  accessible: '无障碍',
  smoking: '可吸烟',
  non_smoking: '无烟',
  twin_beds: '双床',
  king_bed: '大床',
  bathtub: '浴缸',
  balcony: '阳台',
  kitchen: '厨房',
  work_desk: '办公桌',
}

export const AMENITY_LABELS: Record<string, string> = {
  wifi: 'Wi-Fi',
  air_conditioning: '空调',
  heating: '暖气',
  tv: '电视',
  minibar: '迷你吧',
  safe: '保险箱',
  breakfast: '早餐',
  parking: '停车场',
  gym: '健身房',
  pool: '游泳池',
  laundry: '洗衣',
  room_service: '客房服务',
  front_desk_24h: '24 小时前台',
  elevator: '电梯',
  kitchen: '厨房',
  bathtub: '浴缸',
}

export const FACILITY_LABELS: Record<string, string> = {
  ...AMENITY_LABELS,
  restaurant: '餐厅',
  meeting_room: '会议室',
  business_center: '商务中心',
  luggage_storage: '行李寄存',
  airport_shuttle: '机场接送',
}

/** 把后端枚举数组映射为可读标签；未知项原样返回。 */
export function labelList(items: string[] | null | undefined, dict: Record<string, string>): string[] {
  if (!items) return []
  return items.map((k) => dict[k] ?? k)
}
