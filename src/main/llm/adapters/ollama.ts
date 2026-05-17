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

export class OllamaAdapter implements LlmAdapter {
  async generateStream(
    request: LlmGenerateRequest,
    _apiKey: string,
    _provider: LlmProviderConfig,
    onChunk: (chunk: LlmStreamChunk) => void
  ): Promise<void> {
    const response = await fetch('http://localhost:11434/api/chat', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        model: request.providerId || 'llama2',
        messages: request.messages.map(m => ({ role: m.role, content: m.content })),
        stream: true
      })
    })

    if (!response.ok) {
      const err = await readErrorBody(response)
      throw new Error(`Ollama API error: ${err}`)
    }

    if (!response.body) {
      throw new Error('No response body from Ollama')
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
        const lines = chunk.split('\n').filter(Boolean)

        for (const line of lines) {
          try {
            const parsed = JSON.parse(line)
            const content = parsed.message?.content || ''
            if (content) {
              onChunk({ content, done: false })
            }
            if (parsed.done) {
              onChunk({ content: '', done: true })
              return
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
