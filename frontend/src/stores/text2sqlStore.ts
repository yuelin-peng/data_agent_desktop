import { create } from 'zustand'

interface PipelineState {
  stage: string
  sql: string
  tables: string[]
  result: any
  error: any
  loading: boolean
}

interface Text2SqlStore {
  pipelines: Record<string, PipelineState>
  setPipeline: (sessionId: string, state: Partial<PipelineState>) => void
  resetPipeline: (sessionId: string) => void
}

export const useText2SqlStore = create<Text2SqlStore>((set) => ({
  pipelines: {},
  setPipeline: (sessionId, state) =>
    set((store) => ({
      pipelines: {
        ...store.pipelines,
        [sessionId]: {
          ...store.pipelines[sessionId],
          ...state
        }
      }
    })),
  resetPipeline: (sessionId) =>
    set((store) => ({
      pipelines: {
        ...store.pipelines,
        [sessionId]: {
          stage: '',
          sql: '',
          tables: [],
          result: null,
          error: null,
          loading: false
        }
      }
    }))
}))
