import { LlmProviderConfig, LlmGenerateRequest, LlmStreamChunk } from '@shared/types'
import { EventEmitter } from 'events'

export interface LlmAdapter {
  generateStream(
    request: LlmGenerateRequest,
    apiKey: string,
    provider: LlmProviderConfig,
    onChunk: (chunk: LlmStreamChunk) => void
  ): Promise<void>
}

export class LlmProviderManager extends EventEmitter {
  private adapters: Map<string, LlmAdapter> = new Map()
  private defaultProviderId: string | null = null

  registerAdapter(providerType: string, adapter: LlmAdapter): void {
    this.adapters.set(providerType, adapter)
  }

  setDefaultProvider(id: string): void {
    this.defaultProviderId = id
  }

  getDefaultProviderId(): string | null {
    return this.defaultProviderId
  }

  async generateStream(
    provider: LlmProviderConfig,
    apiKey: string,
    request: LlmGenerateRequest
  ): Promise<void> {
    const adapter = this.adapters.get(provider.providerType)
    if (!adapter) {
      throw new Error(`No adapter registered for provider type: ${provider.providerType}`)
    }

    const onChunk = (chunk: LlmStreamChunk) => {
      this.emit('streamChunk', chunk)
    }

    await adapter.generateStream(request, apiKey, provider, onChunk)
  }
}

export const llmProviderManager = new LlmProviderManager()
