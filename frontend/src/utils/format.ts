/** 日期与金额格式化。后端日期为 YYYY-MM-DD（本地日历日），时间为 RFC 3339。 */

const DATE_RE = /^\d{4}-\d{2}-\d{2}$/

/** 本地时区的今天，YYYY-MM-DD。 */
export function today(): string {
  return formatDate(new Date())
}

export function formatDate(d: Date): string {
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

/** 解析 YYYY-MM-DD 为本地午夜 Date；格式非法返回 Invalid Date。 */
export function parseDate(s: string): Date {
  if (!DATE_RE.test(s)) return new Date(NaN)
  const [y, m, d] = s.split('-').map(Number)
  return new Date(y, m - 1, d)
}

export function addDays(s: string, n: number): string {
  const d = parseDate(s)
  d.setDate(d.getDate() + n)
  return formatDate(d)
}

/** 两个 YYYY-MM-DD 之间的整天数（checkOut - checkIn）。 */
export function nightsBetween(checkIn: string, checkOut: string): number {
  const ms = parseDate(checkOut).getTime() - parseDate(checkIn).getTime()
  return Math.round(ms / 86_400_000)
}

const WEEKDAYS = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']

/** "12月01日 周二" */
export function formatShort(s: string): string {
  const d = parseDate(s)
  if (Number.isNaN(d.getTime())) return s
  return `${d.getMonth() + 1}月${String(d.getDate()).padStart(2, '0')}日 ${WEEKDAYS[d.getDay()]}`
}

/** RFC 3339 → "2026-12-01 14:30"（本地时区）。 */
export function formatDateTime(iso: string | null | undefined): string {
  if (!iso) return '—'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  const hh = String(d.getHours()).padStart(2, '0')
  const mm = String(d.getMinutes()).padStart(2, '0')
  return `${formatDate(d)} ${hh}:${mm}`
}

/** "328.00" → "¥328.00"；空值显示 "—"。 */
export function formatMoney(v: string | number | null | undefined): string {
  if (v === null || v === undefined || v === '') return '—'
  const n = typeof v === 'number' ? v : Number(v)
  if (Number.isNaN(n)) return String(v)
  return `¥${n.toFixed(2)}`
}

/** 0.1234 → "12.34%" */
export function formatPercent(v: number, digits = 2): string {
  return `${(v * 100).toFixed(digits)}%`
}

/** 手机号中间打码：138****8000 */
export function maskPhone(p: string): string {
  return p.length === 11 ? `${p.slice(0, 3)}****${p.slice(7)}` : p
}

/** 文件大小/人数等复数不需要；仅用于 "1 间" / "2 晚" 这类中文量词。 */
export function plural(n: number, unit: string): string {
  return `${n} ${unit}`
}
