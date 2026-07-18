import React, { useState, useEffect } from 'react'
import { Plus, Trash2, Key, Check, AlertCircle, Bot, ChevronRight } from 'lucide-react'
import { useModelStore } from '../../stores/modelStore'
import { ModelConfigModal } from '../chat/ModelConfigModal'
import * as App from '../../lib/bindings'

export const LLMSettings: React.FC = () => {
  const { configurations, activeModelId, loadConfigurations, setActiveModel, deleteConfiguration } = useModelStore()
  const [showModelModal, setShowModelModal] = useState(false)
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')
  const [apiKeyModal, setApiKeyModal] = useState<string | null>(null)
  const [apiKeyValue, setApiKeyValue] = useState('')
  const [confirmDelete, setConfirmDelete] = useState<string | null>(null)
  const [globalParams, setGlobalParams] = useState({
    temperature: 0.7,
    maxTokens: 2048,
  })

  useEffect(() => {
    loadConfigurations()
  }, [loadConfigurations])

  const handleSetActive = async (id: string) => {
    setError('')
    try {
      await setActiveModel(id)
      setSuccess('Active model updated')
      setTimeout(() => setSuccess(''), 2000)
    } catch (err: any) {
      setError(err.message || 'Failed to set active model')
    }
  }

  const handleDelete = async (id: string) => {
    setError('')
    setIsLoading(true)
    try {
      await deleteConfiguration(id)
      await loadConfigurations()
      setSuccess('Model deleted')
      setTimeout(() => setSuccess(''), 2000)
    } catch (err: any) {
      setError(err.message || 'Failed to delete model')
    } finally {
      setIsLoading(false)
      setConfirmDelete(null)
    }
  }

  const handleSetApiKey = async () => {
    if (!apiKeyModal || !apiKeyValue) return
    setIsLoading(true)
    try {
      await App.SetModelAPIKey(apiKeyModal, apiKeyValue)
      setSuccess('API key set successfully')
      setApiKeyModal(null)
      setApiKeyValue('')
      setTimeout(() => setSuccess(''), 2000)
    } catch (err: any) {
      setError(err.message || 'Failed to set API key')
    } finally {
      setIsLoading(false)
    }
  }

  const handleValidateKey = async (id: string) => {
    setIsLoading(true)
    setError('')
    try {
      await App.ValidateModelAPIKey(id)
      setSuccess('API key is valid')
      setTimeout(() => setSuccess(''), 2000)
    } catch (err: any) {
      setError(err.message || 'API key validation failed')
    } finally {
      setIsLoading(false)
    }
  }

  const activeModel = configurations.find(c => c.id === activeModelId)

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h3 className="text-lg font-semibold text-gray-800">LLM Configuration</h3>
        <button
          onClick={() => setShowModelModal(true)}
          className="flex items-center gap-2 px-4 py-2 bg-blue-600 text-white text-sm rounded-lg hover:bg-blue-700 transition"
        >
          <Plus size={16} />
          Add Model
        </button>
      </div>

      {error && (
        <div className="flex items-center gap-2 p-3 bg-red-50 text-red-700 rounded-lg text-sm">
          <AlertCircle size={16} />
          {error}
        </div>
      )}

      {success && (
        <div className="flex items-center gap-2 p-3 bg-green-50 text-green-700 rounded-lg text-sm">
          <Check size={16} />
          {success}
        </div>
      )}

      {/* Active Model */}
      {activeModel && (
        <div className="p-4 bg-blue-50 border border-blue-200 rounded-lg">
          <div className="text-xs font-medium text-blue-600 uppercase tracking-wider mb-1">Active Model</div>
          <div className="flex items-center gap-3">
            <Bot size={20} className="text-blue-600" />
            <div>
              <div className="font-medium text-gray-900">{activeModel.name}</div>
              <div className="text-sm text-gray-500">{activeModel.modelIdentifier} · {activeModel.classification}</div>
              {activeModel.classification === 'free' && activeModel.apiKeyUrl && (
                <div className="mt-1 text-xs">
                  <span className="inline-flex items-center gap-1 px-1.5 py-0.5 rounded bg-green-100 text-green-700 font-medium">
                    Free
                  </span>
                  {' '}
                  <a
                    href={activeModel.apiKeyUrl}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="text-blue-600 hover:text-blue-800 hover:underline"
                  >
                    Get your free API key
                  </a>
                </div>
              )}
            </div>
          </div>
        </div>
      )}

      {/* Model List */}
      <div className="space-y-2">
        <h4 className="text-sm font-medium text-gray-700">Configured Models ({configurations.length})</h4>
        {configurations.length === 0 ? (
          <div className="p-8 text-center text-gray-400 border-2 border-dashed border-gray-200 rounded-lg">
            <Bot size={32} className="mx-auto mb-2 text-gray-300" />
            <p className="text-sm">No models configured</p>
            <button
              onClick={() => setShowModelModal(true)}
              className="mt-2 text-sm text-blue-600 hover:text-blue-700"
            >
              Add your first model
            </button>
          </div>
        ) : (
          configurations.map(config => (
            <div
              key={config.id}
              className={`flex items-center justify-between p-3 rounded-lg border ${
                config.id === activeModelId
                  ? 'bg-blue-50 border-blue-200'
                  : 'bg-gray-50 border-gray-200 hover:bg-gray-100'
              }`}
            >
              <div className="flex items-center gap-3">
                <button
                  onClick={() => handleSetActive(config.id)}
                  className={`w-5 h-5 rounded-full border-2 flex items-center justify-center ${
                    config.id === activeModelId
                      ? 'border-blue-600 bg-blue-600'
                      : 'border-gray-300 hover:border-blue-400'
                  }`}
                >
                  {config.id === activeModelId && <Check size={12} className="text-white" />}
                </button>
                <div>
                  <div className="font-medium text-sm text-gray-900">{config.name}</div>
                  <div className="text-xs text-gray-500">
                    {config.modelIdentifier} · {config.baseUrl || 'No URL'}
                  </div>
                  {config.classification === 'free' && config.apiKeyUrl && (
                    <div className="mt-1 text-xs">
                      <a
                        href={config.apiKeyUrl}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="text-blue-600 hover:text-blue-800 hover:underline"
                      >
                        Get your free API key at {config.name.split(' ')[0]}
                      </a>
                    </div>
                  )}
                </div>
                <span className={`text-xs px-2 py-0.5 rounded-full ${
                  config.classification === 'free' ? 'bg-green-100 text-green-700' :
                  config.classification === 'paid' ? 'bg-amber-100 text-amber-700' :
                  'bg-blue-100 text-blue-700'
                }`}>
                  {config.classification}
                </span>
                {config.isPreconfigured && (
                  <span className="text-xs px-2 py-0.5 rounded-full bg-gray-100 text-gray-600">
                    Built-in
                  </span>
                )}
              </div>

              <div className="flex items-center gap-1">
                {config.requiresAuth && (
                  <>
                    <button
                      onClick={() => setApiKeyModal(config.id)}
                      className="p-2 hover:bg-gray-200 rounded transition"
                      title="Set API Key"
                    >
                      <Key size={14} className="text-gray-500" />
                    </button>
                    <button
                      onClick={() => handleValidateKey(config.id)}
                      disabled={isLoading}
                      className="p-2 hover:bg-gray-200 rounded transition disabled:opacity-50"
                      title="Validate API Key"
                    >
                      <Check size={14} className="text-gray-500" />
                    </button>
                  </>
                )}
                {!config.isPreconfigured && (
                  <>
                    {confirmDelete === config.id ? (
                      <div className="flex items-center gap-1">
                        <button
                          type="button"
                          onClick={() => handleDelete(config.id)}
                          disabled={isLoading}
                          className="px-2 py-1 text-xs bg-red-500 text-white rounded hover:bg-red-600 transition disabled:opacity-50"
                        >
                          {isLoading ? 'Deleting...' : 'Confirm'}
                        </button>
                        <button
                          type="button"
                          onClick={() => setConfirmDelete(null)}
                          disabled={isLoading}
                          className="px-2 py-1 text-xs bg-gray-200 text-gray-700 rounded hover:bg-gray-300 transition disabled:opacity-50"
                        >
                          Cancel
                        </button>
                      </div>
                    ) : (
                      <button
                        type="button"
                        onClick={() => setConfirmDelete(config.id)}
                        className="p-2 hover:bg-red-100 rounded transition text-red-500"
                        title="Delete"
                      >
                        <Trash2 size={14} />
                      </button>
                    )}
                  </>
                )}
                <ChevronRight size={14} className="text-gray-300" />
              </div>
            </div>
          ))
        )}
      </div>

      {/* Global Parameters */}
      <div className="border-t border-gray-200 pt-4">
        <h4 className="text-sm font-medium text-gray-700 mb-3">Global Inference Parameters</h4>
        <div className="grid grid-cols-2 gap-4">
          <div>
            <label className="block text-xs font-medium text-gray-600 mb-1">
              Temperature: {globalParams.temperature}
            </label>
            <input
              type="range"
              min="0"
              max="2"
              step="0.1"
              value={globalParams.temperature}
              onChange={(e) => setGlobalParams({ ...globalParams, temperature: parseFloat(e.target.value) })}
              className="w-full"
            />
            <div className="flex justify-between text-xs text-gray-400 mt-1">
              <span>Precise</span>
              <span>Creative</span>
            </div>
          </div>
          <div>
            <label className="block text-xs font-medium text-gray-600 mb-1">
              Max Tokens
            </label>
            <input
              type="number"
              min="1"
              max="128000"
              value={globalParams.maxTokens}
              onChange={(e) => setGlobalParams({ ...globalParams, maxTokens: parseInt(e.target.value) })}
              className="w-full px-3 py-2 border border-gray-300 rounded text-sm"
            />
          </div>
        </div>
      </div>

      {/* API Key Modal */}
      {apiKeyModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50">
          <div className="bg-white rounded-xl shadow-xl w-full max-w-md p-6">
            <h3 className="text-lg font-semibold mb-4">Set API Key</h3>
            <input
              type="password"
              value={apiKeyValue}
              onChange={(e) => setApiKeyValue(e.target.value)}
              placeholder="Enter API key..."
              className="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm mb-4"
            />
            <div className="flex gap-2">
              <button
                onClick={handleSetApiKey}
                disabled={isLoading || !apiKeyValue}
                className="px-4 py-2 bg-blue-600 text-white rounded-lg text-sm hover:bg-blue-700 disabled:opacity-50"
              >
                Save Key
              </button>
              <button
                onClick={() => { setApiKeyModal(null); setApiKeyValue('') }}
                className="px-4 py-2 bg-gray-200 text-gray-700 rounded-lg text-sm hover:bg-gray-300"
              >
                Cancel
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Model Management Modal */}
      <ModelConfigModal
        isOpen={showModelModal}
        onClose={() => {
          setShowModelModal(false)
          loadConfigurations()
        }}
      />
    </div>
  )
}
