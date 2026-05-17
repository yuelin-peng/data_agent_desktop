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

export class AnthropicAdapter implements LlmAdapter {
  async generateStream(
    request: LlmGenerateRequest,
    apiKey: string,
    _provider: LlmProviderConfig,
    onChunk: (chunk: LlmStreamChunk) => void
  ): Promise<void> {
    const response = await fetch('https://api.anthropic.com/v1/messages', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'x-api-key': apiKey,
        'anthropic-version': '2023-06-01'
      },
      body: JSON.stringify({
        model: 'claude-3-opus-20240229',
        messages: request.messages.map(m => ({ role: m.role === 'user' ? 'user' : 'assistant', content: m.content })),
        max_tokens: 4096,
        stream: true
      })
    })

    if (!response.ok) {
      const err = await readErrorBody(response)
      throw new Error(`Anthropic API error: ${err}`)
    }

    if (!response.body) {
      throw new Error('No response body from Anthropic')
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
            const content = parsed.delta?.text || ''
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
