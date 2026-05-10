import { apiFetch } from './api'

export const dashboardApi = {
  overview: () => apiFetch('/api/v1/dashboard'),
}
