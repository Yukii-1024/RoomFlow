import { appRole } from '@/app'
import type {
  AgentChatRequest,
  AgentStatus,
  Availability,
  Booking,
  BookingCreateResponse,
  ChatResponse,
  Dashboard,
  Hotel,
  LoginResponse,
  Occupancy,
  Page,
  Quote,
  Room,
  RoomStatusMatrix,
  RoomType,
  StayOption,
  User,
} from './types'

/** 后端统一错误：HTTP 状态 + 机器码 + 中文说明。 */
export class ApiError extends Error {
  readonly status: number
  readonly code: string

  constructor(status: number, code: string, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

interface Envelope<T> {
  code: string
  message: string
  data: T
}

const TOKEN_KEY = `roomflow.${appRole}.token`

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY)
}

export function setToken(token: string | null) {
  if (token) localStorage.setItem(TOKEN_KEY, token)
  else localStorage.removeItem(TOKEN_KEY)
}

type Query = Record<string, string | number | boolean | undefined | null>

interface RequestOptions {
  query?: Query
  body?: unknown
  /** false 表示公开接口，不带 Authorization。 */
  auth?: boolean
  signal?: AbortSignal
}

function buildQuery(params?: Query): string {
  if (!params) return ''
  const sp = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v === undefined || v === null || v === '') continue
    sp.set(k, String(v))
  }
  const s = sp.toString()
  return s ? `?${s}` : ''
}

async function request<T>(method: string, path: string, opts: RequestOptions = {}): Promise<T> {
  const headers: Record<string, string> = { Accept: 'application/json' }
  const token = getToken()
  if (opts.auth !== false && token) headers.Authorization = `Bearer ${token}`

  let payload: BodyInit | undefined
  if (opts.body !== undefined) {
    headers['Content-Type'] = 'application/json'
    payload = JSON.stringify(opts.body)
  }

  let res: Response
  try {
    res = await fetch(`/api/v1${path}${buildQuery(opts.query)}`, { method, headers, body: payload, signal: opts.signal })
  } catch (e) {
    if (opts.signal?.aborted) throw e
    throw new ApiError(0, 'NETWORK_ERROR', '无法连接服务器')
  }

  let envelope: Envelope<T> | null = null
  try {
    envelope = (await res.json()) as Envelope<T>
  } catch {
    envelope = null
  }

  if (!res.ok) {
    throw new ApiError(res.status, envelope?.code ?? 'HTTP_ERROR', envelope?.message ?? `请求失败（${res.status}）`)
  }
  if (!envelope || envelope.code !== 'OK') {
    throw new ApiError(res.status, envelope?.code ?? 'HTTP_ERROR', envelope?.message ?? '响应格式错误')
  }
  return envelope.data
}

/* ---------- 请求体类型 ---------- */

export interface RoomTypeForm {
  name: string
  description?: string
  base_price: string
  max_guests: number
  area?: number | null
  amenities?: string[]
  features?: string[]
}

export interface RoomForm {
  room_no: string
  room_type_id: number
  features?: string[]
}

export interface QuoteRequest {
  hotel_id: number
  room_type_id: number
  check_in: string
  check_out: string
  guests: number
}

export interface BookingForm {
  hotel_id: number
  room_type_id: number
  check_in: string
  check_out: string
  guests: number
  contact_name: string
  contact_phone: string
  expected_total_amount: string
  special_requests?: string
}

export interface HotelForm {
  name: string
  city: string
  address?: string
  description?: string
  facilities?: string[]
}

/* ---------- 接口 ---------- */

export const api = {
  register: (body: { email: string; password: string; name: string; phone?: string }) =>
    request<User>('POST', '/auth/register', { body: { ...body, role: appRole }, auth: false }),
  login: (body: { email: string; password: string }) =>
    request<LoginResponse>('POST', '/auth/login', { body: { ...body, role: appRole }, auth: false }),

  me: () => request<User>('GET', '/users/me'),
  updateMe: (body: { name?: string; phone?: string }) => request<User>('PATCH', '/users/me', { body }),
  changePassword: (body: { current_password: string; new_password: string }) =>
    request<null>('PATCH', '/users/me/password', { body }),

  listHotels: (query: { city?: string; keyword?: string; page?: number; page_size?: number } = {}) =>
    request<Page<Hotel>>('GET', '/hotels', { query, auth: false }),
  getHotel: (id: number) => request<Hotel>('GET', `/hotels/${id}`, { auth: false }),
  createHotel: (body: HotelForm) => request<Hotel>('POST', '/hotels', { body }),
  updateHotel: (id: number, body: Partial<HotelForm>) => request<Hotel>('PATCH', `/hotels/${id}`, { body }),
  setHotelStatus: (id: number, status: 'active' | 'inactive') =>
    request<Hotel>('PATCH', `/hotels/${id}/status`, { body: { status } }),
  listManagedHotels: () => request<{ items: Hotel[] }>('GET', '/manager/hotels'),
  listManagedRoomTypes: (hotelId: number) =>
    request<{ items: RoomType[] }>('GET', `/manager/hotels/${hotelId}/room-types`),

  listRoomTypes: (hotelId: number) =>
    request<{ items: RoomType[] }>('GET', `/hotels/${hotelId}/room-types`, { auth: false }),
  getRoomType: (id: number) => request<RoomType>('GET', `/room-types/${id}`, { auth: false }),
  createRoomType: (hotelId: number, body: RoomTypeForm) =>
    request<RoomType>('POST', `/hotels/${hotelId}/room-types`, { body }),
  updateRoomType: (id: number, body: Partial<RoomTypeForm>) =>
    request<RoomType>('PATCH', `/room-types/${id}`, { body }),
  setRoomTypeStatus: (id: number, status: 'active' | 'inactive') =>
    request<RoomType>('PATCH', `/room-types/${id}/status`, { body: { status } }),

  listRooms: (hotelId: number) =>
    request<{ items: Room[] }>('GET', `/hotels/${hotelId}/rooms`),
  createRoom: (hotelId: number, body: RoomForm) =>
    request<Room>('POST', `/hotels/${hotelId}/rooms`, { body }),
  updateRoom: (id: number, body: Partial<RoomForm>) =>
    request<Room>('PATCH', `/rooms/${id}`, { body }),
  setRoomStatus: (id: number, status: 'active' | 'maintenance' | 'inactive', reason?: string) =>
    request<Room>('PATCH', `/rooms/${id}/status`, { body: { status, reason } }),
  deleteRoom: (id: number) => request<null>('DELETE', `/rooms/${id}`),

  availability: (hotelId: number, query: { check_in: string; check_out: string; guests?: number }) =>
    request<Availability>('GET', `/hotels/${hotelId}/availability`, { query, auth: false }),
  quote: (body: QuoteRequest) => request<Quote>('POST', '/quotes', { body, auth: false }),

  agentStatus: (signal?: AbortSignal) => request<AgentStatus>('GET', '/agent/status', { signal }),
  agentChat: (body: AgentChatRequest, signal?: AbortSignal) =>
    request<ChatResponse>('POST', '/agent/chat', { body, signal }),
  agentDraft: (body: QuoteRequest, signal?: AbortSignal) =>
    request<StayOption>('POST', '/agent/booking-drafts', { body, signal }),

  createBooking: (body: BookingForm, signal?: AbortSignal) =>
    request<BookingCreateResponse>('POST', '/bookings', { body, signal }),
  listMyBookings: (query: { status?: string; booking_no?: string; check_in_from?: string; check_in_to?: string; page?: number; page_size?: number } = {}) =>
    request<Page<Booking>>('GET', '/bookings', { query }),
  getBooking: (id: number) => request<Booking>('GET', `/bookings/${id}`),
  cancelBooking: (id: number) => request<Booking>('POST', `/bookings/${id}/cancel`),
  listManagedBookings: (query: { hotel_id: number; status?: string; booking_no?: string; check_in_from?: string; check_in_to?: string; check_out_from?: string; check_out_to?: string; page?: number; page_size?: number }) =>
    request<Page<Booking>>('GET', '/manager/bookings', { query }),
  checkIn: (id: number, roomId?: number) =>
    request<Booking>('POST', `/bookings/${id}/check-in`, { body: roomId ? { room_id: roomId } : {} }),
  checkOut: (id: number) => request<Booking>('POST', `/bookings/${id}/check-out`),

  dashboard: (hotelId: number) =>
    request<Dashboard>('GET', '/manager/dashboard', { query: { hotel_id: hotelId } }),
  occupancy: (hotelId: number, startDate: string, endDate: string) =>
    request<Occupancy>('GET', '/manager/statistics/occupancy', {
      query: { hotel_id: hotelId, start_date: startDate, end_date: endDate },
    }),
  roomStatusMatrix: (hotelId: number, startDate: string, endDate: string) =>
    request<RoomStatusMatrix>('GET', '/manager/statistics/room-status', {
      query: { hotel_id: hotelId, start_date: startDate, end_date: endDate },
    }),
}
