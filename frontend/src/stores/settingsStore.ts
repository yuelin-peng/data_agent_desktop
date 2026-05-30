import { create } from 'zustand'

export interface ThemeConfig {
  colorScheme: 'light' | 'dark' | 'system'
  fontSize: 'small' | 'medium' | 'large'
  density: 'compact' | 'comfortable'
  accentColor: string
}

export interface LLMConfig {
  defaultModel: string
  temperature: number
  maxTokens: number
  provider: string
}

export interface SystemConfig {
  autoSaveInterval: number
  startupBehavior: 'last_session' | 'new_session' | 'welcome'
  defaultDataDirectory: string
  telemetryEnabled: boolean
}

export interface AppConfig {
  version: string
  theme: ThemeConfig
  llm: LLMConfig
  system: SystemConfig
}

interface SettingsStore {
  config: AppConfig | null
  isLoading: boolean
  hasUnsavedChanges: boolean
  setConfig: (config: AppConfig | null) => void
  updateTheme: (theme: Partial<ThemeConfig>) => void
  updateLLM: (llm: Partial<LLMConfig>) => void
  updateSystem: (system: Partial<SystemConfig>) => void
  setIsLoading: (loading: boolean) => void
  setHasUnsavedChanges: (unsaved: boolean) => void
}

const defaultConfig: AppConfig = {
  version: '1.0',
  theme: {
    colorScheme: 'system',
    fontSize: 'medium',
    density: 'comfortable',
    accentColor: '#3b82f6',
  },
  llm: {
    defaultModel: 'gpt-4',
    temperature: 0.7,
    maxTokens: 2048,
    provider: 'openai',
  },
  system: {
    autoSaveInterval: 5,
    startupBehavior: 'welcome',
    defaultDataDirectory: '',
    telemetryEnabled: false,
  },
}

export const useSettingsStore = create<SettingsStore>((set) => ({
  config: null,
  isLoading: false,
  hasUnsavedChanges: false,
  setConfig: (config) => set({ config: config ?? defaultConfig, hasUnsavedChanges: false }),
  updateTheme: (theme) =>
    set((state) => {
      const base = state.config ?? defaultConfig
      return {
        config: { ...base, theme: { ...base.theme, ...theme } },
        hasUnsavedChanges: true,
      }
    }),
  updateLLM: (llm) =>
    set((state) => {
      const base = state.config ?? defaultConfig
      return {
        config: { ...base, llm: { ...base.llm, ...llm } },
        hasUnsavedChanges: true,
      }
    }),
  updateSystem: (system) =>
    set((state) => {
      const base = state.config ?? defaultConfig
      return {
        config: { ...base, system: { ...base.system, ...system } },
        hasUnsavedChanges: true,
      }
    }),
  setIsLoading: (loading) => set({ isLoading: loading }),
  setHasUnsavedChanges: (unsaved) => set({ hasUnsavedChanges: unsaved }),
}))
