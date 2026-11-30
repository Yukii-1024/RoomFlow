import { ApiError } from '@/api'
import { toast } from '@/components/ui/toast'

/** 把 ApiError / 未知异常转成可展示文案。 */
export function errorMessage(e: unknown, fallback = '操作失败，请稍后重试'): string {
  if (e instanceof ApiError) return e.message || fallback
  if (e instanceof Error && e.message) return e.message
  return fallback
}

export function reportError(e: unknown, fallback?: string) {
  toast.error(errorMessage(e, fallback))
}
