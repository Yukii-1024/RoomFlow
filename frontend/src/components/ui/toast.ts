import { reactive } from 'vue'

export type ToastTone = 'success' | 'error' | 'info'

export interface Toast {
  id: number
  tone: ToastTone
  message: string
}

const state = reactive<{ items: Toast[] }>({ items: [] })
let seq = 0

function push(tone: ToastTone, message: string, duration = 3200) {
  const id = ++seq
  state.items.push({ id, tone, message })
  if (duration > 0) setTimeout(() => dismiss(id), duration)
  return id
}

function dismiss(id: number) {
  const i = state.items.findIndex((t) => t.id === id)
  if (i !== -1) state.items.splice(i, 1)
}

export const toast = {
  success: (m: string) => push('success', m),
  error: (m: string) => push('error', m, 5000),
  info: (m: string) => push('info', m),
  dismiss,
  state,
}
