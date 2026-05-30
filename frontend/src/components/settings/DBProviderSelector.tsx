import React, { useEffect } from 'react'
import { Database, Check, AlertCircle } from 'lucide-react'
import { useProviderStore } from '../../stores/providerStore'

export const DBProviderSelector: React.FC = () => {
  const { dbProviders, activeProviders, isLoading, error, loadProviders, loadActiveProviders, setActiveDBProvider, clearError } = useProviderStore()

  useEffect(() => {
    loadProviders()
    loadActiveProviders()
  }, [loadProviders, loadActiveProviders])

  const handleSelect = async (id: string) => {
    clearError()
    await setActiveDBProvider(id)
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h3 className="text-lg font-semibold text-gray-800">Database Provider</h3>
        {isLoading && <span className="text-sm text-gray-500">Loading...</span>}
      </div>

      {error && (
        <div className="flex items-center gap-2 p-3 bg-red-50 text-red-700 rounded-lg text-sm">
          <AlertCircle size={16} />
          {error}
        </div>
      )}

      <div className="grid grid-cols-1 gap-3">
        {dbProviders.map((provider) => (
          <button
            key={provider.id}
            onClick={() => handleSelect(provider.id)}
            className={`flex items-center gap-3 p-4 rounded-lg border text-left transition ${
              activeProviders.dbProvider === provider.id
                ? 'bg-blue-50 border-blue-300 ring-1 ring-blue-300'
                : 'bg-white border-gray-200 hover:border-gray-300 hover:bg-gray-50'
            }`}
          >
            <Database size={20} className={activeProviders.dbProvider === provider.id ? 'text-blue-600' : 'text-gray-400'} />
            <div className="flex-1">
              <div className="font-medium text-sm text-gray-900">{provider.displayName}</div>
              <div className="text-xs text-gray-500">{provider.description}</div>
            </div>
            {activeProviders.dbProvider === provider.id && (
              <Check size={18} className="text-blue-600" />
            )}
            {provider.isBuiltin && (
              <span className="text-xs px-2 py-0.5 rounded-full bg-gray-100 text-gray-600">
                Built-in
              </span>
            )}
          </button>
        ))}
      </div>

      {dbProviders.length === 0 && !isLoading && (
        <div className="p-8 text-center text-gray-400 border-2 border-dashed border-gray-200 rounded-lg">
          <Database size={32} className="mx-auto mb-2 text-gray-300" />
          <p className="text-sm">No database providers available</p>
        </div>
      )}
    </div>
  )
}
