import { LlmGenerateRequest, LlmProviderConfig, LlmStreamChunk } from '@shared/types'
import { LlmAdapter } from '../providers'

async function readErrorBody(response: Response): Promise<string> {
  try {
    const text = await response.text()
    const parsed = JSON.parse(text)
    return parsed.error?.message || parsed.message || text || `HTTP ${response.status}`
  } catch {
    return `HTTP ${response.status}: ${response.statusText}`
  }
}

export class GenericOpenAiAdapter implements LlmAdapter {
  async generateStream(
    request: LlmGenerateRequest,
    apiKey: string,
    provider: LlmProviderConfig,
    onChunk: (chunk: LlmStreamChunk) => void
  ): Promise<void> {
    const baseUrl = provider.baseUrl?.trim()
    if (!baseUrl) {
      throw new Error('Base URL is required for custom providers')
    }
    const model = provider.modelName?.trim() || 'default'
    const url = baseUrl.endsWith('/v1/chat/completions') ? baseUrl : `${baseUrl.replace(/\/$/, '')}/v1/chat/completions`

    const response = await fetch(url, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${apiKey}`
      },
      body: JSON.stringify({
        model,
        messages: request.messages.map(m => ({ role: m.role, content: m.content })),
        stream: true
      })
    })

    if (!response.ok) {
      const err = await readErrorBody(response)
      throw new Error(`Custom provider API error: ${err}`)
    }

    if (!response.body) {
      throw new Error('No response body from custom provider')
    }

    const reader = response.body.getReader()
    const decoder = new TextDecoder()

    try {
      while (true) {
        const { done, value } = await reader.read()
        if (done) {
          onChunk({ content: '', done: true })
          break
        }

        const chunk = decoder.decode(value)
        const lines = chunk.split('\n').filter(line => line.trim().startsWith('data:'))

        for (const line of lines) {
          const data = line.replace('data: ', '').trim()
          if (data === '[DONE]') {
            onChunk({ content: '', done: true })
            return
          }
          try {
            const parsed = JSON.parse(data)
            const content = parsed.choices?.[0]?.delta?.content || ''
            if (content) {
              onChunk({ content, done: false })
            }
          } catch {
            // Skip malformed JSON
          }
        }
      }
    } finally {
      reader.releaseLock()
    }
  }
}
