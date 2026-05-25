import * as App from '../../lib/bindings'
import { useSessionStore } from '../../stores/sessionStore'

let lastSavedContent = ''

export function startAutoSave(sessionId: string, getContent: () => string) {
  // Save on window blur only (no periodic timer per spec)
  const handleBlur = () => {
    const content = getContent()
    if (content !== lastSavedContent) {
      saveDraft(sessionId, content)
      lastSavedContent = content
    }
  }
  window.addEventListener('blur', handleBlur)

  // Return cleanup function
  return () => {
    window.removeEventListener('blur', handleBlur)
  }
}

export async function saveDraft(sessionId: string, content: string) {
  try {
    // @ts-ignore
    await App.SaveSessionDraft(sessionId, content)
    lastSavedContent = content
  } catch (err) {
    console.error('Failed to save draft:', err)
  }
}

export async function loadDraft(sessionId: string): Promise<string> {
  try {
    // @ts-ignore
    const draft = await App.GetSessionDraft(sessionId)
    return draft || ''
  } catch (err) {
    console.error('Failed to load draft:', err)
    return ''
  }
}

export async function clearDraft(sessionId: string) {
  try {
    // @ts-ignore
    await App.SaveSessionDraft(sessionId, '')
    lastSavedContent = ''
  } catch (err) {
    console.error('Failed to clear draft:', err)
  }
}

export function useAutoSave(sessionId: string, content: string) {
  const { setDraft } = useSessionStore()

  // Update draft in store
  setDraft(sessionId, content)
}
