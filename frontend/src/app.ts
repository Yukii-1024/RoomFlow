import type { Role } from './api/types'

export const appRole: Role = import.meta.env.MODE === 'manager' ? 'manager' : 'customer'
export const homeRouteName = appRole === 'manager' ? 'manager' : 'home'
