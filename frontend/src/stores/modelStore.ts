import { create } from 'zustand'
import * as App from '../lib/bindings'

export interface ModelConfiguration {
  id: string
  name: string
  provider: 'remote' | 'local'
  baseUrl?: string
  modelIdentifier: string
  classification: 'free' | 'paid' | 'local'
  contextWindow: number
  isPreconfigured: boolean
  isEnabled: boolean
  requiresAuth: boolean
  apiKeyUrl?: string
  customHeaders?: Record<string, string>
}

export interface LocalModelInfo {
  name: string
  provider: string
  baseUrl: string
  size?: string
  isRunning: boolean
}

interface ModelState {
  configurations: ModelConfiguration[]
  activeModelId: string | null
  localModels: LocalModelInfo[]
  isLoading: boolean
  error: string | null
  registryVersion: string | null
}

interface ModelStore extends ModelState {
  loadConfigurations: () => Promise<void>
  setActiveModel: (id: string) => Promise<void>
  discoverLocalModels: () => Promise<void>
  addConfiguration: (config: any) => Promise<void>
  deleteConfiguration: (id: string) => Promise<void>
}

export const useModelStore = create<ModelStore>((set, get) => ({
  configurations: [],
  activeModelId: null,
  localModels: [],
  isLoading: false,
  error: null,
  registryVersion: null,

  loadConfigurations: async () => {
    set({ isLoading: true, error: null })
    try {
      const configs = await App.ListModelConfigurations()
      set({ configurations: configs as ModelConfiguration[], isLoading: false })
      
      // Set first free model as active if none selected
      if (!get().activeModelId && configs.length > 0) {
        const freeModel = configs.find((c: any) => c.classification === 'free')
        if (freeModel) {
          set({ activeModelId: freeModel.id })
        }
      }
    } catch (err: any) {
      set({ error: err.message, isLoading: false })
    }
  },

  setActiveModel: async (id: string) => {
    try {
      await App.SetActiveModel(id)
      set({ activeModelId: id })
    } catch (err: any) {
      set({ error: err.message })
    }
  },

  discoverLocalModels: async () => {
    try {
      const models = await App.DiscoverLocalModels()
      set({ localModels: models as LocalModelInfo[] })
    } catch (err: any) {
      set({ error: err.message })
    }
  },

  addConfiguration: async (config: any) => {
    try {
      await App.AddModelConfiguration(
        config.name,
        config.provider,
        config.baseUrl,
        config.modelIdentifier,
        config.classification,
        config.contextWindow || 4096,
        config.customHeaders ? JSON.stringify(config.customHeaders) : '{}'
      )
      await get().loadConfigurations()
    } catch (err: any) {
      set({ error: err.message })
    }
  },

  deleteConfiguration: async (id: string) => {
    try {
      await App.DeleteModelConfiguration(id)
      await get().loadConfigurations()
    } catch (err: any) {
      set({ error: err.message })
      throw err
    }
  },
}))
