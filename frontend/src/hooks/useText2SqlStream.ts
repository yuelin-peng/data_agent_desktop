import { useEffect, useCallback } from 'react'
import { Events } from '@wailsio/runtime'

interface StreamEvent {
  session_id: string
  event: string
  payload: any
  timestamp: string
}

/** Check if Wails runtime is ready (window exists and wails is injected) */
function isWailsReady(): boolean {
  return typeof window !== 'undefined' && 'wails' in window
}

export function useText2SqlStream(
  sessionId: string,
  onEvent: (event: StreamEvent) => void
) {
  useEffect(() => {
    if (!isWailsReady()) return

    const handler = (data: any) => {
      const event = data as StreamEvent
      if (event.session_id === sessionId) {
        onEvent(event)
      }
    }

    const unsubscribe = Events.On('text2sql:stream', handler)

    return () => {
      unsubscribe()
    }
  }, [sessionId, onEvent])

  // Import dynamically to avoid issues when bindings aren't available
  const execute = useCallback(
    async (connectionId: string, query: string) => {
      const app = await import('../lib/bindings')
      return app.Text2SqlExecute(sessionId, connectionId, query)
    },
    [sessionId]
  )

  const cancel = useCallback(async () => {
    const app = await import('../lib/bindings')
    return app.Text2SqlCancel(sessionId)
  }, [sessionId])

  const loadMore = useCallback(
    async (connectionId: string, sql: string, offset: number) => {
      const app = await import('../lib/bindings')
      return app.Text2SqlLoadMore(sessionId, connectionId, sql, offset)
    },
    [sessionId]
  )

  return { execute, cancel, loadMore }
}
