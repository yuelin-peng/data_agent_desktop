import React, { useEffect, useState } from 'react'
import { ChevronDown, Bot, Lock, Wifi, HardDrive } from 'lucide-react'
import { useModelStore, ModelConfiguration } from '../../stores/modelStore'
import { ContextWarningModal } from './ContextWarningModal'
import * as App from '../../lib/bindings'

export const ModelSelector: React.FC = () => {
  const { configurations, activeModelId, isLoading, loadConfigurations, setActiveModel } = useModelStore()
  const [isOpen, setIsOpen] = useState(false)
  const [showWarning, setShowWarning] = useState(false)
  const [warningMessage, setWarningMessage] = useState('')
  const [pendingModelId, setPendingModelId] = useState('')

  useEffect(() => {
    loadConfigurations()
  }, [])

  const activeModel = configurations.find(c => c.id === activeModelId)

  const freeModels = configurations.filter(c => c.classification === 'free')
  const paidModels = configurations.filter(c => c.classification === 'paid')
  const localModels = configurations.filter(c => c.classification === 'local')

  const handleSelect = async (modelId: string) => {
    if (modelId === activeModelId) {
      setIsOpen(false)
      return
    }

    setPendingModelId(modelId)

    try {
      const result = await App.SwitchModel('current-session', modelId)
      if (result && result.warning) {
        setWarningMessage(result.warning)
        setShowWarning(true)
        setIsOpen(false)
        return
      }
      await setActiveModel(modelId)
      setIsOpen(false)
    } catch (err: any) {
      alert(err.message || 'Failed to switch model')
      setIsOpen(false)
    }
  }

  const handleProceed = async () => {
    await setActiveModel(pendingModelId)
    setShowWarning(false)
    setPendingModelId('')
  }

  const handleStartNewChat = async () => {
    await setActiveModel(pendingModelId)
    setShowWarning(false)
    setPendingModelId('')
    // Conversation reset is handled by the parent component observing activeModelId change
  }

  const handleCancelWarning = () => {
    setShowWarning(false)
    setPendingModelId('')
  }

  const getModelIcon = (classification: string) => {
    switch (classification) {
      case 'free': return <Wifi size={14} className="text-green-500" />
      case 'paid': return <Lock size={14} className="text-amber-500" />
      case 'local': return <HardDrive size={14} className="text-blue-500" />
      default: return <Bot size={14} className="text-gray-500" />
    }
  }

  const renderModelGroup = (title: string, models: ModelConfiguration[]) => {
    if (models.length === 0) return null
    return (
      <div className="py-1">
        <div className="px-3 py-1 text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">
          {title}
        </div>
        {models.map(model => (
          <button
            key={model.id}
            onClick={() => handleSelect(model.id)}
            className={`w-full flex items-center gap-2 px-3 py-2 text-sm hover:bg-gray-100 dark:hover:bg-gray-800 transition-colors ${
              model.id === activeModelId ? 'bg-blue-50 dark:bg-blue-900/30 text-blue-700 dark:text-blue-400' : 'text-gray-700 dark:text-gray-300'
            }`}
          >
            {getModelIcon(model.classification)}
            <span className="flex-1 text-left truncate">{model.name}</span>
            {model.classification === 'free' && (
              <span className="text-xs text-green-600 dark:text-green-400 font-medium">Free</span>
            )}
            {model.classification === 'paid' && (
              <span className="text-xs text-amber-600 dark:text-amber-400 font-medium">Paid</span>
            )}
          </button>
        ))}
      </div>
    )
  }

  return (
    <div className="relative w-full">
      <button
        onClick={() => setIsOpen(!isOpen)}
        disabled={isLoading}
        className="flex items-center gap-2 px-3 py-2 rounded-lg bg-gray-100 dark:bg-gray-800 hover:bg-gray-200 dark:hover:bg-gray-700 transition-colors text-sm font-medium text-gray-700 dark:text-gray-300 w-full"
      >
        <Bot size={16} className="text-blue-500 shrink-0" />
        <span className="flex-1 truncate text-left">
          {isLoading ? 'Loading...' : activeModel?.name || 'Select model...'}
        </span>
        <ChevronDown size={14} className={`shrink-0 transition-transform ${isOpen ? 'rotate-180' : ''}`} />
      </button>

      {isOpen && (
        <>
          <div className="fixed inset-0 z-10" onClick={() => setIsOpen(false)} />
          <div className="absolute bottom-full left-0 mb-1 w-64 bg-white dark:bg-gray-900 rounded-xl shadow-lg border border-gray-200 dark:border-gray-700 z-20 max-h-80 overflow-y-auto">
            {renderModelGroup('Free Remote', freeModels)}
            {renderModelGroup('Paid Remote', paidModels)}
            {renderModelGroup('Local', localModels)}
            
            {configurations.length === 0 && (
              <div className="px-3 py-4 text-sm text-gray-500 dark:text-gray-400 text-center">
                No models available
              </div>
            )}
          </div>
        </>
      )}

      <ContextWarningModal
        isOpen={showWarning}
        warning={warningMessage}
        onProceed={handleProceed}
        onStartNewChat={handleStartNewChat}
        onCancel={handleCancelWarning}
      />
    </div>
  )
}

export default ModelSelector
