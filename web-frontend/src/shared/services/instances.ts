import { apiFetch } from './api'

export const instancesApi = {
  list: () => apiFetch('/api/v1/instances'),
  create: (data: { template_id: number; name: string; symbol: string; initial_usdt: number }) =>
    apiFetch('/api/v1/instances', { method: 'POST', body: JSON.stringify(data) }),
  start: (id: number) => apiFetch(`/api/v1/instances/${id}/start`, { method: 'POST' }),
  stop: (id: number) => apiFetch(`/api/v1/instances/${id}/stop`, { method: 'POST' }),
  delete: (id: number) => apiFetch(`/api/v1/instances/${id}`, { method: 'DELETE' }),
  lots: (id: number) => apiFetch(`/api/v1/instances/${id}/lots`),
  trades: (id: number) => apiFetch(`/api/v1/instances/${id}/trades`),
}
