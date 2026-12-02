/**
 * 与后端 api/openapi.yaml 对应的领域类型。
 * 金额为十进制字符串，日期为 YYYY-MM-DD，系统时间为 RFC 3339。
 */

export type Role = 'customer' | 'manager'
export type HotelStatus = 'active' | 'inactive'
export type RoomTypeStatus = 'active' | 'inactive'
export type RoomStatus = 'active' | 'maintenance' | 'inactive'
export type BookingStatus = 'confirmed' | 'checked_in' | 'checked_out' | 'cancelled'

export interface Envelope<T> {
  code: string
  message: string
  data: T
}

export interface User {
  id: number
  email: string
  name: string
  phone: string
  role: Role
  created_at: string
}

export interface LoginResponse {
  access_token: string
  token_type: 'Bearer'
  expires_in: number
  user: { id: number; name: string; role: Role }
}

export interface Page<T> {
  items: T[]
  page: number
  page_size: number
  total: number
}

export interface Hotel {
  id: number
  name: string
  city: string
  address: string
  description: string
  facilities: string[]
  status: HotelStatus
  created_at: string
  updated_at: string
}

export interface RoomType {
  id: number
  hotel_id: number
  name: string
  description: string
  base_price: string
  max_guests: number
  area: number | null
  amenities: string[]
  features: string[]
  status: RoomTypeStatus
  created_at: string
  updated_at: string
}

export interface Room {
  id: number
  hotel_id: number
  room_type_id: number
  room_type_name: string
  room_no: string
  features: string[]
  status: RoomStatus
  status_reason: string
  created_at: string
  updated_at: string
}

export interface AvailabilityRoomType {
  type_id: number
  name: string
  available_count: number
  max_guests: number
  base_price: string
  features: string[]
}

export interface Availability {
  hotel_id: number
  check_in: string
  check_out: string
  nights: number
  room_types: AvailabilityRoomType[]
}

export interface Quote {
  currency: string
  nights: number
  room_rate_total: string
  fees: string
  total: string
}

export interface AgentStatus {
  enabled: boolean
  framework: 'eino'
  model: string
  message: string
}

export interface AgentMessage {
  role: 'user' | 'assistant'
  content: string
}

export interface AgentChatRequest {
  message: string
  history?: AgentMessage[]
  hotel_id?: number
}

export interface StayOption {
  hotel_id: number
  hotel_name: string
  city: string
  address: string
  room_type_id: number
  room_type_name: string
  check_in: string
  check_out: string
  guests: number
  max_guests: number
  available_count: number
  facilities: string[]
  amenities: string[]
  features: string[]
  quote: Quote
  match_notes: string[]
}

export interface OrderSummary {
  id: number
  booking_no: string
  status: BookingStatus
  hotel_id: number
  hotel_name: string
  room_type_id: number
  room_type_name: string
  check_in: string
  check_out: string
  guests: number
  currency: string
  total_amount: string
}

export interface OrderGroup {
  hotel_id?: number
  items: OrderSummary[]
  page: number
  page_size: number
  total: number
}

export interface ChatResponse {
  reply: string
  options: StayOption[]
  orders: OrderGroup[]
  draft: StayOption | null
  tools_used: string[]
}

export interface Booking {
  id: number
  booking_no: string
  status: BookingStatus
  hotel_id: number
  hotel_name: string
  room_type_id: number
  room_type_name: string
  room_id: number | null
  room_no: string | null
  check_in: string
  check_out: string
  nights: number
  guests: number
  currency: string
  total_amount: string
  contact_name: string
  contact_phone: string
  special_requests: string
  created_at: string
  cancelled_at: string | null
  checked_in_at: string | null
  checked_out_at: string | null
}

export interface BookingCreateResponse {
  id: number
  booking_no: string
  status: 'confirmed'
  total_amount: string
  room_id: null
}

export interface Dashboard {
  hotel_id: number
  total_rooms: number
  occupied_rooms: number
  available_rooms: number
  unavailable_rooms: number
  today_check_ins: number
  today_check_outs: number
}

export interface Occupancy {
  hotel_id: number
  start_date: string
  end_date: string
  total_rooms: number
  room_nights_available: number
  room_nights_occupied: number
  occupancy_rate: number
  revenue_total: string
  order_count: number
  adr: string
  revpar: string
  daily: { date: string; revenue: string }[]
}

export type RoomDayState = 'free' | 'booked' | 'checked_in' | 'maintenance' | 'inactive'

export interface RoomStatusDay {
  date: string
  state: RoomDayState
  booking_id?: number
  booking_no?: string
  contact_name?: string
}

export interface RoomStatusRow {
  id: number
  room_no: string
  room_type_name: string
  status: RoomStatus
  days: RoomStatusDay[]
}

export interface RoomStatusMatrix {
  hotel_id: number
  start_date: string
  end_date: string
  dates: string[]
  unassigned_bookings: number
  rooms: RoomStatusRow[]
}
