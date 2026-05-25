import React, { useEffect, useRef, useState } from 'react'
import { useSessionStore } from '../../stores/sessionStore'

interface ChatMessageListProps {
  sessionId: string
}

export const ChatMessageList: React.FC<ChatMessageListProps> = ({ sessionId }) => {
  const { activeMessages, setActiveMessages, hasMoreMessages, setHasMoreMessages } = useSessionStore()
  const [isLoading, setIsLoading] = useState(false)
  const listRef = useRef<HTMLDivElement>(null)
  const loadedRef = useRef(false)

  const loadMessages = async (offset: number, limit: number) => {
    try {
      // @ts-ignore - Wails runtime binding
      if (window.go?.app?.App?.GetSessionMessages) {
        // @ts-ignore
        const msgs = await window.go.app.App.GetSessionMessages(sessionId, offset, limit)
        return msgs || []
      }
      return []
    } catch (err) {
      console.error('Failed to load messages:', err)
      return []
    }
  }

  const loadMoreMessages = async () => {
    if (isLoading || !hasMoreMessages) return

    setIsLoading(true)
    try {
      const newMessages = await loadMessages(activeMessages.length, 50)
      if (newMessages.length < 50) {
        setHasMoreMessages(false)
      }
      setActiveMessages([...activeMessages, ...newMessages])
    } finally {
      setIsLoading(false)
    }
  }

  const handleScroll = () => {
    const list = listRef.current
    if (!list) return

    // Load more when user scrolls near top
    if (list.scrollTop < 100) {
      loadMoreMessages()
    }
  }

  useEffect(() => {
    // Reset and load initial messages when session changes
    setHasMoreMessages(true)
    setActiveMessages([])
    loadedRef.current = false

    const loadInitial = async () => {
      setIsLoading(true)
      try {
        const msgs = await loadMessages(0, 50)
        setActiveMessages(msgs)
        if (msgs.length < 50) {
          setHasMoreMessages(false)
        }
        loadedRef.current = true
      } finally {
        setIsLoading(false)
      }
    }

    if (sessionId) {
      loadInitial()
    }
  }, [sessionId, setHasMoreMessages, setActiveMessages])

  return (
    <div
      ref={listRef}
      onScroll={handleScroll}
      className="flex-1 overflow-y-auto p-4 space-y-4"
    >
      {isLoading && (
        <div className="text-center py-2">
          <span className="text-sm text-gray-500">Loading more messages...</span>
        </div>
      )}

      {activeMessages.map((msg) => (
        <div
          key={msg.id}
          className={`flex ${msg.role === 'user' ? 'justify-end' : 'justify-start'}`}
        >
          <div
            className={`max-w-[80%] rounded-lg px-4 py-2 ${
              msg.role === 'user'
                ? 'bg-blue-600 text-white'
                : 'bg-gray-100 text-gray-800'
            }`}
          >
            <p className="text-sm whitespace-pre-wrap">{msg.content}</p>
            <span className="text-xs opacity-70 mt-1 block">
              {new Date(msg.timestamp).toLocaleTimeString()}
            </span>
          </div>
        </div>
      ))}

      {!hasMoreMessages && activeMessages.length > 0 && (
        <div className="text-center py-2">
          <span className="text-xs text-gray-400">No more messages</span>
        </div>
      )}
    </div>
  )
}
