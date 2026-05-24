import React, { useState } from 'react'
import { X, Plus, Trash2, Key, Check, AlertCircle } from 'lucide-react'
import { useModelStore } from '../../stores/modelStore'
import * as App from '../../lib/bindings'

interface ModelConfigModalProps {
  isOpen: boolean
  onClose: () => void
}

export const ModelConfigModal: React.FC<ModelConfigModalProps> = ({ isOpen, onClose }) => {
  const { configurations, loadConfigurations } = useModelStore()
  const [isAdding, setIsAdding] = useState(false)
  const [newConfig, setNewConfig] = useState({
    name: '',
    baseUrl: '',
    modelIdentifier: '',
    classification: 'free' as 'free' | 'paid',
    customHeaders: {} as Record<string, string>,
  })
  const [customHeadersRaw, setCustomHeadersRaw] = useState('')
  const [apiKey, setApiKey] = useState('')
  const [selectedModelId, setSelectedModelId] = useState('')
  const [editingModelId, setEditingModelId] = useState('')
  const [editHeadersRaw, setEditHeadersRaw] = useState('')
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  if (!isOpen) return null

  const normalizeJSON = (raw: string): string => {
    // Replace smart quotes with straight quotes
    return raw
      .replace(/[\u201C\u201D]/g, '"')
      .replace(/[\u2018\u2019]/g, "'")
  }

  const parseHeaders = (raw: string): { ok: true; json: string } | { ok: false; error: string } => {
    const trimmed = raw.trim()
    if (!trimmed) return { ok: true, json: '{}' }

    const normalized = normalizeJSON(trimmed)
    try {
      JSON.parse(normalized)
      return { ok: true, json: normalized }
    } catch (e: any) {
      const msg = e.message || 'Invalid JSON'
      return { ok: false, error: `Custom headers must be valid JSON: ${msg}` }
    }
  }

  const handleAdd = async () => {
    setError('')
    try {
      const headersResult = parseHeaders(customHeadersRaw)
      if (!headersResult.ok) {
        setError(headersResult.error)
        return
      }

      const config = await App.AddModelConfiguration(
        newConfig.name,
        'remote',
        newConfig.baseUrl,
        newConfig.modelIdentifier,
        newConfig.classification,
        4096,
        headersResult.json
      )

      if (newConfig.classification === 'paid' && apiKey) {
        await App.SetModelAPIKey((config as any).id, apiKey)
      }

      setSuccess('Model added successfully')
      setIsAdding(false)
      setNewConfig({ name: '', baseUrl: '', modelIdentifier: '', classification: 'free', customHeaders: {} })
      setCustomHeadersRaw('')
      setApiKey('')
      loadConfigurations()
    } catch (err: any) {
      setError(err.message || 'Failed to add model')
    }
  }

  const handleUpdateHeaders = async (configId: string) => {
    setError('')
    try {
      const headersResult = parseHeaders(editHeadersRaw)
      if (!headersResult.ok) {
        setError(headersResult.error)
        return
      }

      const config = configurations.find(c => c.id === configId)
      if (!config) return

      await App.UpdateModelConfiguration(
        configId,
        config.name,
        config.baseUrl || '',
        config.modelIdentifier,
        config.contextWindow,
        headersResult.json
      )

      setSuccess('Headers updated successfully')
      setEditingModelId('')
      setEditHeadersRaw('')
      loadConfigurations()
    } catch (err: any) {
      setError(err.message || 'Failed to update headers')
    }
  }

  const handleDelete = async (id: string) => {
    try {
      await App.DeleteModelConfiguration(id)
      loadConfigurations()
    } catch (err: any) {
      setError(err.message)
    }
  }

  const handleSetApiKey = async () => {
    if (!selectedModelId || !apiKey) return
    try {
      await App.SetModelAPIKey(selectedModelId, apiKey)
      setSuccess('API key set successfully')
      setApiKey('')
      setSelectedModelId('')
    } catch (err: any) {
      setError(err.message)
    }
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50">
      <div className="bg-white rounded-xl shadow-xl w-full max-w-lg max-h-[80vh] overflow-y-auto">
        <div className="flex items-center justify-between p-4 border-b">
          <h2 className="text-lg font-semibold">Model Management</h2>
          <button onClick={onClose} className="p-1 hover:bg-gray-100 rounded-lg">
            <X size={20} />
          </button>
        </div>

        <div className="p-4 space-y-4">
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

          <div className="space-y-2">
            <h3 className="text-sm font-medium text-gray-700">Configured Models</h3>
            {configurations.map(config => (
              <div key={config.id} className="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
                <div>
                  <div className="font-medium text-sm">{config.name}</div>
                  <div className="text-xs text-gray-500">{config.baseUrl}</div>
                </div>
                <div className="flex items-center gap-2">
                  <span className={`text-xs px-2 py-1 rounded-full ${
                    config.classification === 'free' ? 'bg-green-100 text-green-700' :
                    config.classification === 'paid' ? 'bg-amber-100 text-amber-700' :
                    'bg-blue-100 text-blue-700'
                  }`}>
                    {config.classification}
                  </span>
                  {config.requiresAuth && (
                    <button
                      onClick={() => setSelectedModelId(config.id)}
                      className="p-1 hover:bg-gray-200 rounded"
                      title="Set API Key"
                    >
                      <Key size={14} />
                    </button>
                  )}
                  {!config.isPreconfigured && (
                    <>
                      <button
                        onClick={() => {
                          setEditingModelId(config.id)
                          setEditHeadersRaw(config.customHeaders ? JSON.stringify(config.customHeaders, null, 2) : '')
                        }}
                        className="p-1 hover:bg-gray-200 rounded"
                        title="Edit Headers"
                      >
                        <Key size={14} />
                      </button>
                      <button
                        onClick={() => handleDelete(config.id)}
                        className="p-1 hover:bg-red-100 text-red-500 rounded"
                      >
                        <Trash2 size={14} />
                      </button>
                    </>
                  )}
                </div>
              </div>
            ))}
          </div>

          {selectedModelId && (
            <div className="p-3 bg-blue-50 rounded-lg space-y-2">
              <h4 className="text-sm font-medium">Set API Key</h4>
              <input
                type="password"
                value={apiKey}
                onChange={e => setApiKey(e.target.value)}
                placeholder="Enter API key..."
                className="w-full px-3 py-2 border rounded-lg text-sm"
              />
              <div className="flex gap-2">
                <button
                  onClick={handleSetApiKey}
                  className="px-3 py-1.5 bg-blue-600 text-white rounded-lg text-sm hover:bg-blue-700"
                >
                  Save Key
                </button>
                <button
                  onClick={() => { setSelectedModelId(''); setApiKey('') }}
                  className="px-3 py-1.5 bg-gray-200 text-gray-700 rounded-lg text-sm hover:bg-gray-300"
                >
                  Cancel
                </button>
              </div>
            </div>
          )}

          {editingModelId && (
            <div className="p-3 bg-amber-50 rounded-lg space-y-2">
              <h4 className="text-sm font-medium">Edit Custom Headers</h4>
              <textarea
                value={editHeadersRaw}
                onChange={e => setEditHeadersRaw(e.target.value)}
                placeholder='{"User-Agent": "opencode/1.0"}'
                className="w-full px-3 py-2 border rounded-lg text-sm font-mono"
                rows={3}
              />
              <div className="flex gap-2">
                <button
                  onClick={() => handleUpdateHeaders(editingModelId)}
                  className="px-3 py-1.5 bg-blue-600 text-white rounded-lg text-sm hover:bg-blue-700"
                >
                  Save Headers
                </button>
                <button
                  onClick={() => { setEditingModelId(''); setEditHeadersRaw('') }}
                  className="px-3 py-1.5 bg-gray-200 text-gray-700 rounded-lg text-sm hover:bg-gray-300"
                >
                  Cancel
                </button>
              </div>
            </div>
          )}

          {!isAdding ? (
            <button
              onClick={() => setIsAdding(true)}
              className="flex items-center gap-2 px-4 py-2 bg-gray-100 hover:bg-gray-200 rounded-lg text-sm font-medium"
            >
              <Plus size={16} />
              Add Custom Model
            </button>
          ) : (
            <div className="space-y-3 p-3 border rounded-lg">
              <h4 className="text-sm font-medium">Add New Model</h4>
              <input
                value={newConfig.name}
                onChange={e => setNewConfig({ ...newConfig, name: e.target.value })}
                placeholder="Model name (e.g., My GPT-4)"
                className="w-full px-3 py-2 border rounded-lg text-sm"
              />
              <input
                value={newConfig.baseUrl}
                onChange={e => setNewConfig({ ...newConfig, baseUrl: e.target.value })}
                placeholder="Base URL (e.g., https://api.openai.com/v1)"
                className="w-full px-3 py-2 border rounded-lg text-sm"
              />
              <input
                value={newConfig.modelIdentifier}
                onChange={e => setNewConfig({ ...newConfig, modelIdentifier: e.target.value })}
                placeholder="Model ID (e.g., gpt-4)"
                className="w-full px-3 py-2 border rounded-lg text-sm"
              />
              <select
                value={newConfig.classification}
                onChange={e => setNewConfig({ ...newConfig, classification: e.target.value as 'free' | 'paid' })}
                className="w-full px-3 py-2 border rounded-lg text-sm"
              >
                <option value="free">Free</option>
                <option value="paid">Paid (requires API key)</option>
              </select>
              {newConfig.classification === 'paid' && (
                <input
                  type="password"
                  value={apiKey}
                  onChange={e => setApiKey(e.target.value)}
                  placeholder="API Key"
                  className="w-full px-3 py-2 border rounded-lg text-sm"
                />
              )}
              <div>
                <label className="block text-xs font-medium text-gray-600 mb-1">Custom HTTP Headers (optional JSON)</label>
                <textarea
                  value={customHeadersRaw}
                  onChange={e => setCustomHeadersRaw(e.target.value)}
                  placeholder='{"User-Agent": "opencode/1.0"}'
                  className="w-full px-3 py-2 border rounded-lg text-sm font-mono"
                  rows={3}
                />
              </div>
              <div className="flex gap-2">
                <button
                  onClick={handleAdd}
                  className="px-3 py-1.5 bg-blue-600 text-white rounded-lg text-sm hover:bg-blue-700"
                >
                  Add Model
                </button>
                <button
                  onClick={() => { setIsAdding(false); setError(''); setCustomHeadersRaw('') }}
                  className="px-3 py-1.5 bg-gray-200 text-gray-700 rounded-lg text-sm hover:bg-gray-300"
                >
                  Cancel
                </button>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}

export default ModelConfigModal
