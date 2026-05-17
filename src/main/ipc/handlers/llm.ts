import { ipcMain } from 'electron'
import { DA_LLM } from '../channels'
import { LlmProviderRepository } from '../../db/llm-provider'
import { llmProviderManager } from '../../llm/providers'
import { OpenAiAdapter } from '../../llm/adapters/openai'
import { AnthropicAdapter } from '../../llm/adapters/anthropic'
import { OllamaAdapter } from '../../llm/adapters/ollama'
import { DeepSeekAdapter } from '../../llm/adapters/deepseek'
import { KimiAdapter } from '../../llm/adapters/kimi'
import { GenericOpenAiAdapter } from '../../llm/adapters/generic-openai'
import { LlmProviderConfig, LlmStreamChunk } from '@shared/types'

export function registerLlmHandlers(llmRepo: LlmProviderRepository): void {
  // Register adapters
  llmProviderManager.registerAdapter('openai', new OpenAiAdapter())
  llmProviderManager.registerAdapter('anthropic', new AnthropicAdapter())
  llmProviderManager.registerAdapter('ollama', new OllamaAdapter())
  llmProviderManager.registerAdapter('deepseek', new DeepSeekAdapter())
  llmProviderManager.registerAdapter('kimi', new KimiAdapter())
  llmProviderManager.registerAdapter('custom', new GenericOpenAiAdapter())

  ipcMain.handle(`${DA_LLM}:listProviders`, async (): Promise<LlmProviderConfig[]> => {
    return llmRepo.list()
  })

  ipcMain.handle(`${DA_LLM}:createProvider`, async (_event, config: Omit<LlmProviderConfig, 'id'>, apiKey: string): Promise<LlmProviderConfig> => {
    return llmRepo.create({ ...config, apiKey })
  })

  ipcMain.handle(`${DA_LLM}:updateProvider`, async (_event, id: string, config: Partial<LlmProviderConfig>, apiKey?: string): Promise<LlmProviderConfig> => {
    return llmRepo.update(id, apiKey ? { ...config, apiKey } : config)
  })

  ipcMain.handle(`${DA_LLM}:deleteProvider`, async (_event, id: string): Promise<void> => {
    llmRepo.delete(id)
  })

  ipcMain.handle(`${DA_LLM}:setDefaultProvider`, async (_event, id: string): Promise<void> => {
    llmRepo.setDefault(id)
    llmProviderManager.setDefaultProvider(id)
  })

  ipcMain.handle(`${DA_LLM}:generateStream`, async (_event, request): Promise<void> => {
    const provider = llmRepo.getById(request.providerId)
    if (!provider) throw new Error('Provider not found')

    const apiKey = llmRepo.getApiKey(provider.id)
    if (!apiKey) throw new Error('API key not found')

    await llmProviderManager.generateStream(provider, apiKey, request)
  })

  // Stream chunk events forwarded to renderer
  llmProviderManager.on('streamChunk', (_chunk: LlmStreamChunk) => {
    // This would need to be sent to the specific renderer window
    // For now, we'll handle this in the chat handler
  })
}
