import { create } from 'zustand'

interface QueryResult {
  sessionId: string
  sql: string
  status: string
  columns: string[]
  rows: any[][]
  visualizationType?: string
  executionTimeMs: number
}

interface QueryStore {
  currentQuery: string
  currentResult: QueryResult | null
  isLoading: boolean
  setCurrentQuery: (query: string) => void
  setCurrentResult: (result: QueryResult | null) => void
  setIsLoading: (loading: boolean) => void
  reset: () => void
}

export const useQueryStore = create<QueryStore>((set) => ({
  currentQuery: '',
  currentResult: null,
  isLoading: false,
  setCurrentQuery: (query) => set({ currentQuery: query }),
  setCurrentResult: (result) => set({ currentResult: result }),
  setIsLoading: (loading) => set({ isLoading: loading }),
  reset: () => set({ currentQuery: '', currentResult: null, isLoading: false }),
}))
