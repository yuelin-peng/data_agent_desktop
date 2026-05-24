import React from 'react'
import { ChatSession } from '../../stores/sessionStore'

interface SessionGroupProps {
  connectionName: string
  sessions: ChatSession[]
  activeSessionId?: string
  onSelectSession: (sessionId: string) => void
}

export const SessionGroup: React.FC<SessionGroupProps> = ({
  connectionName,
  sessions,
  activeSessionId,
  onSelectSession,
}) => {
  if (sessions.length === 0) return null

  return (
    <div className="mb-4">
      <div className="px-4 py-2 bg-gray-100 text-xs font-semibold text-gray-600 uppercase tracking-wider">
        {connectionName}
      </div>
      <div className="bg-white">
        {sessions.map((session) => (
          <button
            key={session.id}
            onClick={() => onSelectSession(session.id)}
            className={`w-full px-4 py-3 text-left border-b border-gray-50 hover:bg-gray-50 transition ${
              activeSessionId === session.id
                ? 'bg-blue-50 border-l-4 border-l-blue-500'
                : 'border-l-4 border-l-transparent'
            }`}
          >
            <div className="text-sm font-medium text-gray-800 truncate">
              {session.name}
            </div>
            <div className="flex items-center justify-between mt-1">
              <span className="text-xs text-gray-400">
                {session.messageCount} messages
              </span>
              <span className="text-xs text-gray-400">
                {new Date(session.createdAt).toLocaleDateString()}
              </span>
            </div>
          </button>
        ))}
      </div>
    </div>
  )
}
