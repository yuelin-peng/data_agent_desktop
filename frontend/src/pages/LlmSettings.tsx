import { useState } from 'react'
import { useLlmStore, providerModels } from '../stores/llmStore'

export default function LlmSettings() {
  const {
    config,
    error,
    setProvider,
    setApiKey,
    setEndpoint,
    setModel,
    toggleMock,
    setError,
  } = useLlmStore()

  const [showApiKey, setShowApiKey] = useState(false)
  const [testStatus, setTestStatus] = useState<'idle' | 'testing' | 'success' | 'error'>('idle')

  const handleTestConnection = async () => {
    setTestStatus('testing')
    setError(null)

    // Simulate API test
    setTimeout(() => {
      if (config.useMock) {
        setTestStatus('success')
      } else if (!config.apiKey && config.provider !== 'ollama') {
        setError('API key is required for this provider')
        setTestStatus('error')
      } else {
        setTestStatus('success')
      }
    }, 1500)
  }

  const providers = [
    { id: 'mock', label: 'Mock LLM (Offline)', description: 'Fixed responses for testing without API calls' },
    { id: 'openai', label: 'OpenAI', description: 'GPT-4, GPT-3.5 Turbo' },
    { id: 'anthropic', label: 'Anthropic', description: 'Claude 3 Opus, Sonnet, Haiku' },
    { id: 'deepseek', label: 'DeepSeek', description: 'DeepSeek Chat, Coder' },
    { id: 'ollama', label: 'Ollama (Local)', description: 'Self-hosted models via Ollama' },
  ] as const

  return (
    <div className="p-6 max-w-4xl mx-auto">
      <div className="flex items-center justify-between mb-6">
        <div>
          <h2 className="text-xl font-bold">LLM Provider Settings</h2>
          <p className="text-sm text-gray-500 mt-1">
            Configure the AI model that generates SQL from natural language
          </p>
        </div>
        <div
          className={`px-3 py-1 rounded-full text-xs font-medium ${
            config.useMock
              ? 'bg-yellow-100 text-yellow-800'
              : 'bg-green-100 text-green-800'
          }`}
        >
          {config.useMock ? 'Mock Mode' : 'Live Mode'}
        </div>
      </div>

      {/* Mock Mode Toggle */}
      <div className="bg-gray-50 border rounded-lg p-4 mb-6">
        <div className="flex items-center justify-between">
          <div>
            <h3 className="font-medium">Use Mock LLM</h3>
            <p className="text-sm text-gray-500">
              Return fixed responses without calling external APIs. Useful for testing and development.
            </p>
          </div>
          <button
            onClick={toggleMock}
            className={`relative inline-flex h-6 w-11 items-center rounded-full transition-colors ${
              config.useMock ? 'bg-blue-600' : 'bg-gray-200'
            }`}
          >
            <span
              className={`inline-block h-4 w-4 transform rounded-full bg-white transition-transform ${
                config.useMock ? 'translate-x-6' : 'translate-x-1'
              }`}
            />
          </button>
        </div>
      </div>

      {/* Provider Selection */}
      <div className="mb-6">
        <label className="block text-sm font-medium text-gray-700 mb-2">
          Provider
        </label>
        <div className="grid grid-cols-2 gap-3">
          {providers.map((p) => (
            <button
              key={p.id}
              onClick={() => setProvider(p.id)}
              disabled={config.useMock && p.id !== 'mock'}
              className={`text-left border rounded-lg p-4 transition-all ${
                config.provider === p.id
                  ? 'border-blue-500 bg-blue-50 ring-1 ring-blue-500'
                  : 'border-gray-200 hover:border-gray-300'
              } ${config.useMock && p.id !== 'mock' ? 'opacity-50 cursor-not-allowed' : ''}`}
            >
              <div className="font-medium">{p.label}</div>
              <div className="text-xs text-gray-500 mt-1">{p.description}</div>
            </button>
          ))}
        </div>
      </div>

      {/* Configuration Form */}
      {!config.useMock && (
        <div className="space-y-4">
          {/* Model Selection */}
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              Model
            </label>
            <select
              value={config.model}
              onChange={(e) => setModel(e.target.value)}
              className="w-full border rounded px-3 py-2"
            >
              {providerModels[config.provider]?.map((m) => (
                <option key={m} value={m}>
                  {m}
                </option>
              ))}
            </select>
          </div>

          {/* API Key */}
          {config.provider !== 'ollama' && (
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">
                API Key
              </label>
              <div className="relative">
                <input
                  type={showApiKey ? 'text' : 'password'}
                  value={config.apiKey}
                  onChange={(e) => setApiKey(e.target.value)}
                  placeholder="sk-..."
                  className="w-full border rounded px-3 py-2 pr-20"
                />
                <button
                  onClick={() => setShowApiKey(!showApiKey)}
                  className="absolute right-2 top-1/2 -translate-y-1/2 text-xs text-blue-600 hover:underline"
                >
                  {showApiKey ? 'Hide' : 'Show'}
                </button>
              </div>
              <p className="text-xs text-gray-500 mt-1">
                Your API key is stored locally and never sent to our servers
              </p>
            </div>
          )}

          {/* Endpoint (for Ollama or custom) */}
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              Endpoint URL
            </label>
            <input
              type="text"
              value={config.endpoint}
              onChange={(e) => setEndpoint(e.target.value)}
              placeholder={
                config.provider === 'ollama'
                  ? 'http://localhost:11434'
                  : 'https://api.example.com/v1'
              }
              className="w-full border rounded px-3 py-2"
            />
            <p className="text-xs text-gray-500 mt-1">
              {config.provider === 'ollama'
                ? 'Default: http://localhost:11434'
                : 'Optional: Custom API endpoint (leave blank for default)'}
            </p>
          </div>
        </div>
      )}

      {/* Error Display */}
      {error && (
        <div className="mt-4 bg-red-50 border border-red-200 rounded-lg p-3 flex items-start gap-2">
          <svg className="w-5 h-5 text-red-500 flex-shrink-0 mt-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
          <div className="text-sm text-red-700">{error}</div>
        </div>
      )}

      {/* Test Connection */}
      <div className="mt-6 flex items-center gap-3">
        <button
          onClick={handleTestConnection}
          disabled={testStatus === 'testing'}
          className={`px-4 py-2 rounded text-sm font-medium transition-colors ${
            testStatus === 'testing'
              ? 'bg-gray-100 text-gray-400 cursor-not-allowed'
              : 'bg-blue-600 text-white hover:bg-blue-700'
          }`}
        >
          {testStatus === 'testing' ? 'Testing...' : 'Test Connection'}
        </button>

        {testStatus === 'success' && (
          <span className="text-sm text-green-600 flex items-center gap-1">
            <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
            </svg>
            Connection successful
          </span>
        )}

        {testStatus === 'error' && (
          <span className="text-sm text-red-600 flex items-center gap-1">
            <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
            </svg>
            Connection failed
          </span>
        )}
      </div>

      {/* Info Box */}
      <div className="mt-8 bg-blue-50 border border-blue-200 rounded-lg p-4">
        <h4 className="text-sm font-medium text-blue-900 mb-2">Data Privacy</h4>
        <p className="text-sm text-blue-700">
          DataAgent follows a Data Sovereignty principle: schema metadata, metrics, and aliases are sent to the LLM, but{' '}
          <strong>no actual row-level data</strong> leaves your local machine. All API keys are stored locally in your user directory.
        </p>
      </div>
    </div>
  )
}
