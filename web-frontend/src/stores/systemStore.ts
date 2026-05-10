import { create } from 'zustand'

interface SystemState {
  agentConnected: boolean
  apiConfigured: boolean
  setStatus: (connected: boolean, configured: boolean) => void
}

export const useSystemStore = create<SystemState>((set) => ({
  agentConnected: false,
  apiConfigured: false,
  setStatus: (agentConnected, apiConfigured) => set({ agentConnected, apiConfigured }),
}))
