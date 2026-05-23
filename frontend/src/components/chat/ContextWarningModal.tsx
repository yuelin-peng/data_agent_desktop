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
      <div className="bg-white rounded-xl shadow-xl w-full max-w-md mx-4">
        <div className="flex items-center justify-between p-4 border-b">
          <div className="flex items-center gap-2 text-amber-600">
            <AlertTriangle size={20} />
            <h2 className="text-lg font-semibold">Context Window Warning</h2>
          </div>
          <button onClick={onCancel} className="p-1 hover:bg-gray-100 rounded-lg">
            <X size={20} />
          </button>
        </div>

        <div className="p-4 space-y-4">
          <p className="text-sm text-gray-700">{warning}</p>

          <div className="bg-amber-50 p-3 rounded-lg text-sm text-amber-800">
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
              className="flex items-center justify-center gap-2 w-full px-4 py-2.5 bg-gray-100 text-gray-700 rounded-lg text-sm font-medium hover:bg-gray-200 transition-colors"
            >
              <MessageSquarePlus size={16} />
              Start New Chat
            </button>
            <button
              onClick={onCancel}
              className="px-4 py-2 text-sm text-gray-500 hover:text-gray-700 transition-colors"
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
