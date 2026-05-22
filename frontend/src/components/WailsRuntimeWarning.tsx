import { useState, useEffect } from 'react'
import { AlertTriangle } from 'lucide-react'

export function WailsRuntimeWarning() {
  const [showWarning, setShowWarning] = useState(false)

  useEffect(() => {
    // Wails v3 injects window.wails, not window.go
    const isWails = typeof window !== 'undefined' && 'wails' in window
    setShowWarning(!isWails)
  }, [])

  if (!showWarning) return null

  return (
    <div className="fixed top-0 left-0 right-0 z-50 bg-amber-50 border-b border-amber-200 px-4 py-2">
      <div className="flex items-center justify-center gap-2 text-amber-800 text-sm">
        <AlertTriangle size={16} />
        <span className="font-medium">
          Not running in Wails. Backend features are unavailable.
        </span>
        <span className="text-amber-600 hidden sm:inline">
          Run with: <code className="bg-amber-100 px-1 py-0.5 rounded">./scripts/start.sh dev</code>
        </span>
        <button 
          onClick={() => setShowWarning(false)}
          className="ml-2 text-amber-600 hover:text-amber-900"
        >
          ✕
        </button>
      </div>
    </div>
  )
}
