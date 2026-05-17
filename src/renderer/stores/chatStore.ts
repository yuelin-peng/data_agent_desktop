import { create } from 'zustand'
import { ChatSession, ChatMessageType, SqlCard, QueryResult } from '@shared/types'

interface ChatStore {
  sessions: ChatSession[]
  activeSessionId: string | null
  messages: ChatMessageType[]
  sqlCards: Record<string, SqlCard>
  queryResults: Record<string, QueryResult>
  isStreaming: boolean
  error: string | null
  setSessions: (sessions: ChatSession[]) => void
  setActiveSession: (sessionId: string | null) => void
  setMessages: (messages: ChatMessageType[]) => void
  addMessage: (message: ChatMessageType) => void
  setSqlCard: (sqlCard: SqlCard) => void
  setQueryResult: (sqlCardId: string, result: QueryResult) => void
  setIsStreaming: (streaming: boolean) => void
  setError: (error: string | null) => void
}

export const useChatStore = create<ChatStore>((set) => ({
  sessions: [],
  activeSessionId: null,
  messages: [],
  sqlCards: {},
  queryResults: {},
  isStreaming: false,
  error: null,
  setSessions: (sessions) => set({ sessions }),
  setActiveSession: (sessionId) => set({ activeSessionId: sessionId }),
  setMessages: (messages) => set({ messages }),
  addMessage: (message) => set((state) => ({ messages: [...state.messages, message] })),
  setSqlCard: (sqlCard) => set((state) => ({
    sqlCards: { ...state.sqlCards, [sqlCard.id]: sqlCard }
  })),
  setQueryResult: (sqlCardId, result) => set((state) => ({
    queryResults: { ...state.queryResults, [sqlCardId]: result }
  })),
  setIsStreaming: (isStreaming) => set({ isStreaming }),
  setError: (error) => set({ error })
}))
