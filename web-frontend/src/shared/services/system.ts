import { apiFetch } from './api'

export const systemApi = {
  agentStatus: () => apiFetch<{ connected: boolean; api_configured: boolean }>('/api/v1/agents/status'),
}
