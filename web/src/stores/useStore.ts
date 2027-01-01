import { create } from 'zustand'
import type { Account, QuotaSummary } from '../types'
import { accountsApi } from '../lib/api'

interface AppState {
  accounts: Account[]
  summary: QuotaSummary | null
  activeId: string | null
  loading: boolean
  error: string | null

  // Actions
  load: () => Promise<void>
  activate: (id: string) => Promise<void>
  refresh: (id: string) => Promise<void>
  remove: (id: string) => Promise<void>
  add: (data: { name: string; accessToken: string; authMethod?: string }) => Promise<void>
  setError: (msg: string | null) => void
}

export const useStore = create<AppState>((set, get) => ({
  accounts: [],
  summary: null,
  activeId: null,
  loading: false,
  error: null,

  load: async () => {
    set({ loading: true, error: null })
    try {
      const [accounts, summary] = await Promise.all([
        accountsApi.list(),
        accountsApi.quotaSummary(),
      ])
      const accs = accounts ?? []
      const active = accs.find((a) => a.isActive)
      set({
        accounts: accs,
        summary,
        activeId: active?.id ?? null,
        loading: false,
      })
    } catch (e) {
      set({ error: (e as Error).message, loading: false })
    }
  },

  activate: async (id) => {
    await accountsApi.activate(id)
    set((s) => ({
      activeId: id,
      accounts: s.accounts.map((a) => ({ ...a, isActive: a.id === id })),
    }))
  },

  refresh: async (id) => {
    await accountsApi.refresh(id)
    // Reload seluruh list supaya snapshot konsisten
    await get().load()
  },

  remove: async (id) => {
    await accountsApi.remove(id)
    await get().load()
  },

  add: async (data) => {
    await accountsApi.create(data)
    await get().load()
  },

  setError: (msg) => set({ error: msg }),
}))
