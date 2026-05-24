import React from 'react'
import { useSettingsStore } from '../../stores/settingsStore'

export const LLMSettings: React.FC = () => {
  const { config, updateLLM } = useSettingsStore()

  if (!config) return null

  return (
    <div className="space-y-6">
      <h3 className="text-lg font-semibold text-gray-800">LLM Configuration</h3>

      <div>
        <label className="block text-sm font-medium text-gray-700 mb-2">
          Default Model
        </label>
        <input
          type="text"
          value={config.llm.defaultModel}
          onChange={(e) => updateLLM({ defaultModel: e.target.value })}
          className="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:ring-2 focus:ring-blue-500"
        />
      </div>

      <div>
        <label className="block text-sm font-medium text-gray-700 mb-2">
          Provider
        </label>
        <select
          value={config.llm.provider}
          onChange={(e) => updateLLM({ provider: e.target.value })}
          className="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:ring-2 focus:ring-blue-500"
        >
          <option value="openai">OpenAI</option>
          <option value="anthropic">Anthropic</option>
          <option value="local">Local</option>
        </select>
      </div>

      <div>
        <label className="block text-sm font-medium text-gray-700 mb-2">
          Temperature: {config.llm.temperature}
        </label>
        <input
          type="range"
          min="0"
          max="2"
          step="0.1"
          value={config.llm.temperature}
          onChange={(e) => updateLLM({ temperature: parseFloat(e.target.value) })}
          className="w-full"
        />
      </div>

      <div>
        <label className="block text-sm font-medium text-gray-700 mb-2">
          Max Tokens
        </label>
        <input
          type="number"
          value={config.llm.maxTokens}
          onChange={(e) => updateLLM({ maxTokens: parseInt(e.target.value) })}
          className="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:ring-2 focus:ring-blue-500"
        />
      </div>
    </div>
  )
}
