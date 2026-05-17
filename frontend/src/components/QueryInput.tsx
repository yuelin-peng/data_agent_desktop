import { useState } from 'react'
import { useQueryStore } from '../stores/queryStore'

export default function QueryInput() {
  const [input, setInput] = useState('')
  const { setCurrentQuery, setIsLoading, setCurrentResult, addToHistory } = useQueryStore()

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!input.trim()) return

    setCurrentQuery(input)
    setIsLoading(true)

    // Simulate API call
    setTimeout(() => {
      const result = {
        sessionId: Date.now().toString(),
        sql: `SELECT * FROM orders WHERE question LIKE '%${input}%' LIMIT 100`,
        status: 'success',
        columns: ['id', 'region', 'sales', 'order_date'],
        rows: [
          [1, 'North', 150000, '2024-01-15'],
          [2, 'South', 120000, '2024-01-16'],
          [3, 'East', 180000, '2024-01-17'],
        ],
        executionTimeMs: 2500,
      }
      setCurrentResult(result)
      addToHistory(result)
      setIsLoading(false)
    }, 1500)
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
