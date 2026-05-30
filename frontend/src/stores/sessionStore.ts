import { create } from 'zustand'

export interface ChatSession {
  id: string
  name: string
  connectionId: string
  connectionName: string
  createdAt: string
  deletedAt?: string
  messageCount: number
}

export interface ChatMessage {
  id: string
  sessionId: string
  role: 'user' | 'assistant'
  content: string
  modelId?: string
  timestamp: string
}

export interface SessionGroup {
  connectionId: string
  connectionName: string
  sessions: ChatSession[]
}

interface SessionStore {
  groups: SessionGroup[]
  activeSession: ChatSession | null
  activeMessages: ChatMessage[]
  searchQuery: string
  isLoading: boolean
  hasMoreMessages: boolean
  drafts: Record<string, string>
  setGroups: (groups: SessionGroup[]) => void
  setActiveSession: (session: ChatSession | null) => void
  setActiveMessages: (messages: ChatMessage[]) => void
  appendMessages: (messages: ChatMessage[]) => void
  setSearchQuery: (query: string) => void
  setIsLoading: (loading: boolean) => void
  setHasMoreMessages: (hasMore: boolean) => void
  setDraft: (sessionId: string, draft: string) => void
  getDraft: (sessionId: string) => string
  addSession: (session: ChatSession) => void
  updateSession: (session: ChatSession) => void
  removeSession: (sessionId: string) => void
}

export const useSessionStore = create<SessionStore>((set, get) => ({
  groups: [],
  activeSession: null,
  activeMessages: [],
  searchQuery: '',
  isLoading: false,
  hasMoreMessages: false,
  drafts: {},
  setGroups: (groups) => set({ groups }),
  setActiveSession: (session) => set({ activeSession: session, activeMessages: [] }),
  setActiveMessages: (messages) => set({ activeMessages: messages }),
  appendMessages: (messages) => set((state) => ({ activeMessages: [...state.activeMessages, ...messages] })),
  setSearchQuery: (query) => set({ searchQuery: query }),
  setIsLoading: (loading) => set({ isLoading: loading }),
  setHasMoreMessages: (hasMore) => set({ hasMoreMessages: hasMore }),
  setDraft: (sessionId, draft) =>
    set((state) => ({
      drafts: { ...state.drafts, [sessionId]: draft },
    })),
  getDraft: (sessionId) => get().drafts[sessionId] || '',
  addSession: (session) =>
    set((state) => {
      const groupIndex = state.groups.findIndex((g) => g.connectionId === session.connectionId)
      if (groupIndex >= 0) {
        const newGroups = [...state.groups]
        newGroups[groupIndex] = {
          ...newGroups[groupIndex],
          sessions: [session, ...newGroups[groupIndex].sessions],
        }
        return { groups: newGroups }
      }
      return {
        groups: [
          ...state.groups,
          {
            connectionId: session.connectionId,
            connectionName: session.connectionName,
            sessions: [session],
          },
        ],
      }
    }),
  updateSession: (session) =>
    set((state) => {
      const newGroups = state.groups.map((g) => ({
        ...g,
        sessions: g.sessions.map((s) => (s.id === session.id ? session : s)),
      }))
      return { groups: newGroups }
    }),
  removeSession: (sessionId) =>
    set((state) => {
      const newGroups = state.groups
        .map((g) => ({
          ...g,
          sessions: g.sessions.filter((s) => s.id !== sessionId),
        }))
        .filter((g) => g.sessions.length > 0)
      const newDrafts = { ...state.drafts }
      delete newDrafts[sessionId]
      return { groups: newGroups, activeSession: state.activeSession?.id === sessionId ? null : state.activeSession, drafts: newDrafts }
    }),
}))
