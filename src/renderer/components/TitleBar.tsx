import React, { useState, useEffect } from 'react'
import { Minus, X, Maximize2 } from 'lucide-react'

export const TitleBar: React.FC = () => {
  const [isMaximized, setIsMaximized] = useState(false)
  const isMac = navigator.platform.toUpperCase().indexOf('MAC') >= 0

  useEffect(() => {
    window.electron.window.isMaximized().then(setIsMaximized)
    const unsubscribe = window.electron.window.onMaximizeChange((maximized) => {
      setIsMaximized(maximized)
    })
    return unsubscribe
  }, [])

  const handleMinimize = () => window.electron.window.minimize()
  const handleMaximize = () => window.electron.window.maximize()
  const handleClose = () => window.electron.window.close()

  if (isMac) {
    return (
      <div className="drag-region flex h-11 shrink-0 items-center justify-between border-b border-slate-100/80 bg-white/90 backdrop-blur-md">
        <div className="no-drag flex items-center gap-2 px-4">
          <button
            onClick={handleClose}
            className="flex h-3.5 w-3.5 items-center justify-center rounded-full bg-red-400 transition-all duration-150 hover:bg-red-500 hover:scale-110 group"
            aria-label="Close"
          >
            <X size={9} className="text-transparent group-hover:text-red-900 opacity-0 group-hover:opacity-100 transition-opacity" />
          </button>
          <button
            onClick={handleMinimize}
            className="flex h-3.5 w-3.5 items-center justify-center rounded-full bg-amber-400 transition-all duration-150 hover:bg-amber-500 hover:scale-110 group"
            aria-label="Minimize"
          >
            <Minus size={9} className="text-transparent group-hover:text-amber-900 opacity-0 group-hover:opacity-100 transition-opacity" />
          </button>
          <button
            onClick={handleMaximize}
            className="flex h-3.5 w-3.5 items-center justify-center rounded-full bg-green-400 transition-all duration-150 hover:bg-green-500 hover:scale-110 group"
            aria-label="Maximize"
          >
            <Maximize2 size={9} className="text-transparent group-hover:text-green-900 opacity-0 group-hover:opacity-100 transition-opacity" />
          </button>
        </div>
        <div className="pointer-events-none absolute inset-x-0 flex items-center justify-center">
          <span className="text-sm font-medium text-slate-500">NextGen Text2SQL</span>
        </div>
        <div className="w-24" />
      </div>
    )
  }

  return (
    <div className="drag-region flex h-11 shrink-0 items-center justify-between border-b border-slate-100 bg-white">
      <div className="flex items-center gap-3 px-4">
        <div className="flex h-7 w-7 items-center justify-center rounded-lg bg-gradient-to-br from-primary-500 to-primary-700 shadow-soft">
          <span className="text-xs font-bold text-white">T2</span>
        </div>
        <span className="text-sm font-medium text-slate-700">NextGen Text2SQL</span>
      </div>
      <div className="no-drag flex items-center">
        <button
          onClick={handleMinimize}
          className="flex h-11 w-12 items-center justify-center text-slate-500 transition-colors hover:bg-slate-50"
          aria-label="Minimize"
        >
          <Minus size={16} />
        </button>
        <button
          onClick={handleMaximize}
          className="flex h-11 w-12 items-center justify-center text-slate-500 transition-colors hover:bg-slate-50"
          aria-label={isMaximized ? 'Restore' : 'Maximize'}
        >
          {isMaximized ? <Maximize2 size={14} /> : <Maximize2 size={14} className="rotate-90" />}
        </button>
        <button
          onClick={handleClose}
          className="flex h-11 w-12 items-center justify-center text-slate-500 transition-colors hover:bg-red-50 hover:text-red-500"
          aria-label="Close"
        >
          <X size={16} />
        </button>
      </div>
    </div>
  )
}
