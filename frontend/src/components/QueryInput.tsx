import { useState } from 'react'
import { useQueryStore } from '../stores/queryStore'
import { useConnectionStore } from '../stores/connectionStore'
import * as App from '../lib/bindings'

export default function QueryInput() {
  const [input, setInput] = useState('')
  const { setCurrentQuery, setIsLoading, setCurrentResult } = useQueryStore()
  const { activeConnection } = useConnectionStore()

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!input.trim()) return

    if (!activeConnection) {
      alert('Please select a database connection first')
      return
    }

    setCurrentQuery(input)
    setIsLoading(true)

    try {
      const result = await App.QueryExecute({
        connectionId: activeConnection.id,
        naturalLanguage: input,
        visualizationType: 'table',
      })
      setCurrentResult(result)
    } catch (error: any) {
      setCurrentResult({
        sessionId: '',
        sql: '',
        status: 'error',
        columns: ['Error'],
        rows: [[error?.message || 'Unknown error occurred']],
        executionTimeMs: 0,
      })
    } finally {
      setIsLoading(false)
    }
  }

  return (
    <form onSubmit={handleSubmit} className="flex gap-2">
      <input
        type="text"
        value={input}
        onChange={(e) => setInput(e.target.value)}
        placeholder="Ask a question about your data..."
        className="flex-1 border rounded px-4 py-2 text-lg"
      />
      <button
        type="submit"
        className="bg-blue-600 text-white px-6 py-2 rounded hover:bg-blue-700"
      >
        Ask
      </button>
    </form>
  )
}
