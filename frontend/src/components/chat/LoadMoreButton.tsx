import React from 'react'
import { ChevronDown } from 'lucide-react'

interface LoadMoreButtonProps {
  onLoadMore: () => void
  isLoading?: boolean
  loadedCount: number
}

export const LoadMoreButton: React.FC<LoadMoreButtonProps> = ({
  onLoadMore,
  isLoading = false,
  loadedCount
}) => {
  return (
    <button
      onClick={onLoadMore}
      disabled={isLoading}
      className="flex w-full items-center justify-center gap-2 rounded-xl border border-slate-200 bg-white py-3 text-sm font-medium text-slate-600 shadow-sm transition-all hover:border-blue-300 hover:bg-blue-50 hover:text-blue-600 disabled:opacity-50"
    >
      {isLoading ? (
        <>
          <div className="h-4 w-4 animate-spin rounded-full border-2 border-slate-300 border-t-blue-500" />
          Loading more...
        </>
      ) : (
        <>
          <ChevronDown size={16} />
          Load More Results
          <span className="rounded-full bg-slate-100 px-2 py-0.5 text-xs text-slate-500">
            {loadedCount} loaded
          </span>
        </>
      )}
    </button>
  )
}
