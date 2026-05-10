import { create } from 'zustand'

interface User {
  id: number
  email: string
  role: string
  plan: string
}

interface AuthState {
  token: string | null
  user: User | null
  loading: boolean
  login: (token: string, user: User) => void
  logout: () => void
  setLoading: (v: boolean) => void
}

export const useAuthStore = create<AuthState>((set) => ({
  token: localStorage.getItem('qs_token'),
  user: null,
  loading: true,
  login: (token, user) => {
    localStorage.setItem('qs_token', token)
    set({ token, user, loading: false })
  },
  logout: () => {
    localStorage.removeItem('qs_token')
    set({ token: null, user: null, loading: false })
  },
  setLoading: (loading) => set({ loading }),
}))
