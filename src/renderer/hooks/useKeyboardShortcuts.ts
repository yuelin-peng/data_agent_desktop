import { useEffect } from 'react'

export function useKeyboardShortcuts(): void {
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      const isMac = navigator.platform.toUpperCase().indexOf('MAC') >= 0
      const mod = isMac ? e.metaKey : e.ctrlKey

      if (mod && e.key === 'k') {
        e.preventDefault()
        // Focus chat input
        const chatInput = document.querySelector<HTMLInputElement>('[data-chat-input]')
        chatInput?.focus()
      }

      if (mod && e.key === 'd') {
        e.preventDefault()
        // Create new dashboard
        window.dispatchEvent(new CustomEvent('create-dashboard'))
      }

      if (mod && e.shiftKey && e.key === 'E') {
        e.preventDefault()
        // Export image
        window.dispatchEvent(new CustomEvent('export-image'))
      }

      if (e.key === 'Escape') {
        // Close modals
        const modal = document.querySelector('[role="dialog"]')
        if (modal) {
          const closeButton = modal.querySelector<HTMLButtonElement>('[aria-label="Close"]')
          closeButton?.click()
        }
      }
    }

    document.addEventListener('keydown', handleKeyDown)
    return () => document.removeEventListener('keydown', handleKeyDown)
  }, [])
}
