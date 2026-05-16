import { create } from 'zustand'

interface KnowledgeStore {
  metrics: any[]
  aliases: any[]
  documents: any[]
  setMetrics: (metrics: any[]) => void
  setAliases: (aliases: any[]) => void
  setDocuments: (documents: any[]) => void
  addMetric: (metric: any) => void
  addAlias: (alias: any) => void
  addDocument: (document: any) => void
}

export const useKnowledgeStore = create<KnowledgeStore>((set) => ({
  metrics: [],
  aliases: [],
  documents: [],
  setMetrics: (metrics) => set({ metrics }),
  setAliases: (aliases) => set({ aliases }),
  setDocuments: (documents) => set({ documents }),
  addMetric: (metric) =>
    set((state) => ({ metrics: [...state.metrics, metric] })),
  addAlias: (alias) =>
    set((state) => ({ aliases: [...state.aliases, alias] })),
  addDocument: (document) =>
    set((state) => ({ documents: [...state.documents, document] })),
}))
