export interface ChatMessageType {
  id: string
  role: 'user' | 'assistant' | 'system'
  content: string
  sqlCardId?: string
  createdAt: number
}

export interface SqlCard {
  id: string
  sql: string
  title: string
  explanation?: string
  executionStatus: 'pending' | 'success' | 'error' | 'blocked'
  executionTimeMs?: number
  rowCount?: number
  pinnedToDashboardId?: string
}

export interface QueryResult {
  columns: string[]
  rows: (string | number | null)[][]
}
