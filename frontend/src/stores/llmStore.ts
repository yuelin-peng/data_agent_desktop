import { create } from 'zustand'

export type LLMProvider = 'mock' | 'openai' | 'anthropic' | 'deepseek' | 'ollama'

export interface LLMConfig {
  provider: LLMProvider
  apiKey: string
  endpoint: string
  model: string
  useMock: boolean
}

interface LlmStore {
  config: LLMConfig
  isLoading: boolean
  error: string | null
  setConfig: (config: Partial<LLMConfig>) => void
  setApiKey: (apiKey: string) => void
  setProvider: (provider: LLMProvider) => void
  setEndpoint: (endpoint: string) => void
  setModel: (model: string) => void
  toggleMock: () => void
  setError: (error: string | null) => void
  setIsLoading: (loading: boolean) => void
  reset: () => void
}

const defaultConfig: LLMConfig = {
  provider: 'mock',
  apiKey: '',
  endpoint: '',
  model: '',
  useMock: true,
}

const providerModels: Record<LLMProvider, string[]> = {
  mock: ['Mock LLM'],
  openai: ['gpt-4', 'gpt-4-turbo', 'gpt-3.5-turbo'],
  anthropic: ['claude-3-opus', 'claude-3-sonnet', 'claude-3-haiku'],
  deepseek: ['deepseek-chat', 'deepseek-coder'],
  ollama: ['llama2', 'codellama', 'mistral'],
}

export const useLlmStore = create<LlmStore>((set) => ({
  config: { ...defaultConfig },
  isLoading: false,
  error: null,

  setConfig: (partial) =>
    set((state) => ({ config: { ...state.config, ...partial } })),

  setApiKey: (apiKey) =>
    set((state) => ({ config: { ...state.config, apiKey } })),

  setProvider: (provider) =>
    set((state) => ({
      config: {
        ...state.config,
        provider,
        model: providerModels[provider][0] || '',
      },
    })),

  setEndpoint: (endpoint) =>
    set((state) => ({ config: { ...state.config, endpoint } })),

  setModel: (model) =>
    set((state) => ({ config: { ...state.config, model } })),

  toggleMock: () =>
    set((state) => ({
      config: { ...state.config, useMock: !state.config.useMock },
    })),

  setError: (error) => set({ error }),
  setIsLoading: (isLoading) => set({ isLoading }),

  reset: () => set({ config: { ...defaultConfig }, error: null }),
}))

export { providerModels }
