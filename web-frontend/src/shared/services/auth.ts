import { apiFetch } from './api'

export const authApi = {
  register: (email: string, password: string) =>
    apiFetch('/api/v1/auth/register', { method: 'POST', body: JSON.stringify({ email, password }) }),
  login: (email: string, password: string) =>
    apiFetch<{ token: string; user: any }>('/api/v1/auth/login', { method: 'POST', body: JSON.stringify({ email, password }) }),
  me: () => apiFetch('/api/v1/auth/me'),
}
