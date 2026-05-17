import { create } from 'zustand'

interface QueryResult {
  sessionId: string
  sql: string
  status: string
  columns: string[]
  rows: any[][]
  rowCount?: number
  visualizationType?: string
  executionTimeMs: number
}

interface QueryStore {
  currentQuery: string
  currentResult: QueryResult | null
  isLoading: boolean
  history: QueryResult[]
  setCurrentQuery: (query: string) => void
  setCurrentResult: (result: QueryResult | null) => void
  setIsLoading: (loading: boolean) => void
  addToHistory: (result: QueryResult) => void
}

export const useQueryStore = create<QueryStore>((set) => ({
  currentQuery: '',
  currentResult: null,
  isLoading: false,
  history: [],
  setCurrentQuery: (query) => set({ currentQuery: query }),
  setCurrentResult: (result) => set({ currentResult: result }),
  setIsLoading: (loading) => set({ isLoading: loading }),
  addToHistory: (result) =>
    set((state) => ({ history: [result, ...state.history] })),
}))
