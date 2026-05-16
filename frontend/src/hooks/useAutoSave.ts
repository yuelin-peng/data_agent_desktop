import { useState, useEffect } from 'react'

export function useAutoSave(callback: () => void, delay: number = 2000) {
  const [hasChanges, setHasChanges] = useState(false)

  useEffect(() => {
    if (!hasChanges) return

    const timer = setTimeout(() => {
      callback()
      setHasChanges(false)
    }, delay)

    return () => clearTimeout(timer)
  }, [hasChanges, callback, delay])

  return { hasChanges, setHasChanges }
}
