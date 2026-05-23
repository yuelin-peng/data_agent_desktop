import React, { useEffect, useState } from 'react'
import { ChevronDown, Bot, Lock, Wifi, HardDrive } from 'lucide-react'
import { useModelStore, ModelConfiguration } from '../../stores/modelStore'
import { ContextWarningModal } from './ContextWarningModal'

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

    // For MVP, directly switch without calling backend SwitchModel
    // In future iterations, this would call App.SwitchModel() and show warning modal
    setPendingModelId(modelId)
    
    // Check if new model has smaller context window
    const newModel = configurations.find(c => c.id === modelId)
    if (newModel && newModel.contextWindow < 4096) {
      setWarningMessage(`This model has a smaller context window (${newModel.contextWindow} tokens). Earlier conversation context may be truncated.`)
      setShowWarning(true)
      setIsOpen(false)
    } else {
      setActiveModel(modelId)
      setIsOpen(false)
    }
  }

  const handleProceed = () => {
    setActiveModel(pendingModelId)
    setShowWarning(false)
    setPendingModelId('')
  }

  const handleStartNewChat = () => {
    setActiveModel(pendingModelId)
    setShowWarning(false)
    setPendingModelId('')
    // TODO: Reset conversation in parent component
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
        <div className="px-3 py-1 text-xs font-semibold text-gray-500 uppercase tracking-wider">
          {title}
        </div>
        {models.map(model => (
          <button
            key={model.id}
            onClick={() => handleSelect(model.id)}
            className={`w-full flex items-center gap-2 px-3 py-2 text-sm hover:bg-gray-100 transition-colors ${
              model.id === activeModelId ? 'bg-blue-50 text-blue-700' : 'text-gray-700'
            }`}
          >
            {getModelIcon(model.classification)}
            <span className="flex-1 text-left truncate">{model.name}</span>
            {model.classification === 'free' && (
              <span className="text-xs text-green-600 font-medium">Free</span>
            )}
            {model.classification === 'paid' && (
              <span className="text-xs text-amber-600 font-medium">Paid</span>
            )}
          </button>
        ))}
      </div>
    )
  }

  return (
    <div className="relative">
      <button
        onClick={() => setIsOpen(!isOpen)}
        disabled={isLoading}
        className="flex items-center gap-2 px-3 py-1.5 rounded-lg bg-gray-100 hover:bg-gray-200 transition-colors text-sm font-medium text-gray-700 min-w-[180px]"
      >
        <Bot size={16} className="text-blue-500" />
        <span className="flex-1 truncate text-left">
          {isLoading ? 'Loading...' : activeModel?.name || 'Select model...'}
        </span>
        <ChevronDown size={14} className={`transition-transform ${isOpen ? 'rotate-180' : ''}`} />
      </button>

      {isOpen && (
        <>
          <div className="fixed inset-0 z-10" onClick={() => setIsOpen(false)} />
          <div className="absolute top-full left-0 mt-1 w-64 bg-white rounded-xl shadow-lg border border-gray-200 z-20 max-h-80 overflow-y-auto">
            {renderModelGroup('Free Remote', freeModels)}
            {renderModelGroup('Paid Remote', paidModels)}
            {renderModelGroup('Local', localModels)}
            
            {configurations.length === 0 && (
              <div className="px-3 py-4 text-sm text-gray-500 text-center">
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
