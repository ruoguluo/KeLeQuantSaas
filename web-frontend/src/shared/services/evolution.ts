import { apiFetch } from './api'

export const evolutionApi = {
  createTask: (data: any) => apiFetch('/api/v1/evolution/tasks', { method: 'POST', body: JSON.stringify(data) }),
  listTasks: () => apiFetch('/api/v1/evolution/tasks'),
  promote: (taskId: number) => apiFetch(`/api/v1/evolution/tasks/${taskId}/promote`, { method: 'POST' }),
  champion: () => apiFetch('/api/v1/genome/champion'),
  challengers: () => apiFetch('/api/v1/genome/challengers'),
}
