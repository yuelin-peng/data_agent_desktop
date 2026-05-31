import { create } from 'zustand'
import {
  ListAvailableDBProviders,
  ListAvailableLLMProviders,
  GetActiveProviders,
  SetActiveDBProvider,
  SetActiveLLMProvider,
  ReloadProviderRegistry,
} from '../lib/bindings/provider-shim'

export interface ProviderType {
  id: string
  displayName: string
  description: string
  category: 'db' | 'llm'
  schema: Record<string, unknown>
  defaultConfig: Record<string, unknown>
  isBuiltin: boolean
  isEnabled: boolean
}

interface ActiveProviders {
  dbProvider: string
  llmProvider: string
}

interface ProviderState {
  dbProviders: ProviderType[]
  llmProviders: ProviderType[]
  activeProviders: ActiveProviders
  isLoading: boolean
  error: string | null
  loadProviders: () => Promise<void>
  loadActiveProviders: () => Promise<void>
  setActiveDBProvider: (id: string) => Promise<void>
  setActiveLLMProvider: (id: string) => Promise<void>
  reloadRegistry: () => Promise<void>
  clearError: () => void
}

export const useProviderStore = create<ProviderState>((set, get) => ({
  dbProviders: [],
  llmProviders: [],
  activeProviders: { dbProvider: '', llmProvider: '' },
  isLoading: false,
  error: null,

  loadProviders: async () => {
    set({ isLoading: true, error: null })
    try {
      const [dbProviders, llmProviders] = await Promise.all([
        ListAvailableDBProviders(),
        ListAvailableLLMProviders(),
      ])
      set({
        dbProviders: dbProviders as ProviderType[],
        llmProviders: llmProviders as ProviderType[],
        isLoading: false,
      })
    } catch (err: any) {
      set({ error: err.message || 'Failed to load providers', isLoading: false })
    }
  },

  loadActiveProviders: async () => {
    try {
      const active = await GetActiveProviders()
      set({ activeProviders: active as ActiveProviders })
    } catch (err: any) {
      set({ error: err.message || 'Failed to load active providers' })
    }
  },

  setActiveDBProvider: async (id: string) => {
    set({ isLoading: true, error: null })
    try {
      await SetActiveDBProvider(id)
      await get().loadActiveProviders()
      set({ isLoading: false })
    } catch (err: any) {
      set({ error: err.message || 'Failed to set active DB provider', isLoading: false })
    }
  },

  setActiveLLMProvider: async (id: string) => {
    set({ isLoading: true, error: null })
    try {
      await SetActiveLLMProvider(id)
      await get().loadActiveProviders()
      set({ isLoading: false })
    } catch (err: any) {
      set({ error: err.message || 'Failed to set active LLM provider', isLoading: false })
    }
  },

  reloadRegistry: async () => {
    set({ isLoading: true, error: null })
    try {
      await ReloadProviderRegistry()
      await get().loadProviders()
      set({ isLoading: false })
    } catch (err: any) {
      set({ error: err.message || 'Failed to reload registry', isLoading: false })
    }
  },

  clearError: () => set({ error: null }),
}))
