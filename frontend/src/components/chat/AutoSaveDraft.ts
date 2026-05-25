import { useSessionStore } from '../../stores/sessionStore'

let autoSaveInterval: ReturnType<typeof setInterval> | null = null
let lastSavedContent = ''

export function startAutoSave(sessionId: string, getContent: () => string) {
  stopAutoSave()

  // Auto-save every 5 seconds
  autoSaveInterval = setInterval(() => {
    const content = getContent()
    if (content && content !== lastSavedContent) {
      saveDraft(sessionId, content)
      lastSavedContent = content
    }
  }, 5000)

  // Save on window blur
  const handleBlur = () => {
    const content = getContent()
    if (content && content !== lastSavedContent) {
      saveDraft(sessionId, content)
      lastSavedContent = content
    }
  }
  window.addEventListener('blur', handleBlur)

  // Return cleanup function
  return () => {
    stopAutoSave()
    window.removeEventListener('blur', handleBlur)
  }
}

export function stopAutoSave() {
  if (autoSaveInterval) {
    clearInterval(autoSaveInterval)
    autoSaveInterval = null
  }
}

export function saveDraft(sessionId: string, content: string) {
  // Store in localStorage for recovery
  try {
    const drafts = JSON.parse(localStorage.getItem('chat_drafts') || '{}')
    drafts[sessionId] = {
      content,
      timestamp: new Date().toISOString(),
    }
    localStorage.setItem('chat_drafts', JSON.stringify(drafts))
  } catch (err) {
    console.error('Failed to save draft:', err)
  }
}

export function loadDraft(sessionId: string): string {
  try {
    const drafts = JSON.parse(localStorage.getItem('chat_drafts') || '{}')
    const draft = drafts[sessionId]
    if (draft) {
      return draft.content
    }
  } catch (err) {
    console.error('Failed to load draft:', err)
  }
  return ''
}

export function clearDraft(sessionId: string) {
  try {
    const drafts = JSON.parse(localStorage.getItem('chat_drafts') || '{}')
    delete drafts[sessionId]
    localStorage.setItem('chat_drafts', JSON.stringify(drafts))
    lastSavedContent = ''
  } catch (err) {
    console.error('Failed to clear draft:', err)
  }
}

export function useAutoSave(_sessionId: string, content: string) {
  const { setDraftMessage } = useSessionStore()

  // Update draft in store
  setDraftMessage(content)
}
