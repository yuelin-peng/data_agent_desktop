import React from 'react'
import { AlertTriangle, X, ArrowRight, MessageSquarePlus } from 'lucide-react'

interface ContextWarningModalProps {
  isOpen: boolean
  warning: string
  onProceed: () => void
  onStartNewChat: () => void
  onCancel: () => void
}

export const ContextWarningModal: React.FC<ContextWarningModalProps> = ({
  isOpen,
  warning,
  onProceed,
  onStartNewChat,
  onCancel,
}) => {
  if (!isOpen) return null

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50">
      <div className="bg-white dark:bg-gray-900 rounded-xl shadow-xl w-full max-w-md mx-4 border border-gray-200 dark:border-gray-800">
        <div className="flex items-center justify-between p-4 border-b border-gray-200 dark:border-gray-800">
          <div className="flex items-center gap-2 text-amber-600 dark:text-amber-400">
            <AlertTriangle size={20} />
            <h2 className="text-lg font-semibold text-gray-900 dark:text-gray-100">Context Window Warning</h2>
          </div>
          <button onClick={onCancel} className="p-1 hover:bg-gray-100 dark:hover:bg-gray-800 rounded-lg transition-colors text-gray-500 dark:text-gray-400">
            <X size={20} />
          </button>
        </div>

        <div className="p-4 space-y-4">
          <p className="text-sm text-gray-700 dark:text-gray-300">{warning}</p>

          <div className="bg-amber-50 dark:bg-amber-900/20 p-3 rounded-lg text-sm text-amber-800 dark:text-amber-400 border border-amber-100 dark:border-amber-900/30">
            Earlier messages in this conversation may not be visible to the new model.
          </div>

          <div className="flex flex-col gap-2">
            <button
              onClick={onProceed}
              className="flex items-center justify-center gap-2 w-full px-4 py-2.5 bg-blue-600 text-white rounded-lg text-sm font-medium hover:bg-blue-700 transition-colors"
            >
              <ArrowRight size={16} />
              Proceed Anyway
            </button>
            <button
              onClick={onStartNewChat}
              className="flex items-center justify-center gap-2 w-full px-4 py-2.5 bg-gray-100 dark:bg-gray-800 text-gray-700 dark:text-gray-300 rounded-lg text-sm font-medium hover:bg-gray-200 dark:hover:bg-gray-700 transition-colors"
            >
              <MessageSquarePlus size={16} />
              Start New Chat
            </button>
            <button
              onClick={onCancel}
              className="px-4 py-2 text-sm text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-200 transition-colors"
            >
              Cancel
            </button>
          </div>
        </div>
      </div>
    </div>
  )
}

export default ContextWarningModal
