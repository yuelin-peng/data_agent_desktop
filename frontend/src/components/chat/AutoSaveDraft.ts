import { useSessionStore } from '../../stores/sessionStore'

let lastSavedContent = ''

/** Get the Wails runtime app object (injected at runtime) */
function getApp(): any {
  return (window as any).go?.app?.App
}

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
    const app = getApp()
    if (!app?.SaveSessionDraft) {
      console.error('Wails runtime not ready: SaveSessionDraft not available')
      return
    }
    await app.SaveSessionDraft(sessionId, content)
    lastSavedContent = content
  } catch (err) {
    console.error('Failed to save draft:', err)
  }
}

export async function loadDraft(sessionId: string): Promise<string> {
  try {
    const app = getApp()
    if (!app?.GetSessionDraft) {
      console.error('Wails runtime not ready: GetSessionDraft not available')
      return ''
    }
    const draft = await app.GetSessionDraft(sessionId)
    return draft || ''
  } catch (err) {
    console.error('Failed to load draft:', err)
    return ''
  }
}

export async function clearDraft(sessionId: string) {
  try {
    const app = getApp()
    if (!app?.SaveSessionDraft) {
      console.error('Wails runtime not ready: SaveSessionDraft not available')
      return
    }
    await app.SaveSessionDraft(sessionId, '')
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
