import { useState } from 'react'
import { useKnowledgeStore } from '../stores/knowledgeStore'

export default function MetricBuilder() {
  const { metrics, addMetric } = useKnowledgeStore()
  const [form, setForm] = useState({ name: '', formula: '', description: '' })

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    addMetric({ id: Date.now().toString(), ...form })
    setForm({ name: '', formula: '', description: '' })
  }

  return (
    <div className="p-6">
      <h2 className="text-xl font-bold mb-4">Business Metrics</h2>
      
      <form onSubmit={handleSubmit} className="mb-6 space-y-4">
        <input
          type="text"
          placeholder="Metric Name (e.g., Gross Profit)"
          value={form.name}
          onChange={(e) => setForm({ ...form, name: e.target.value })}
          className="w-full border rounded px-3 py-2"
        />
        <input
          type="text"
          placeholder="Formula (e.g., Revenue - Cost)"
          value={form.formula}
          onChange={(e) => setForm({ ...form, formula: e.target.value })}
          className="w-full border rounded px-3 py-2"
        />
        <input
          type="text"
          placeholder="Description"
          value={form.description}
          onChange={(e) => setForm({ ...form, description: e.target.value })}
          className="w-full border rounded px-3 py-2"
        />
        <button type="submit" className="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700">
          Add Metric
        </button>
      </form>

      <div className="space-y-2">
        {metrics.map((metric) => (
          <div key={metric.id} className="border rounded p-3">
            <div className="font-medium">{metric.name}</div>
            <div className="text-sm text-gray-600">{metric.formula}</div>
          </div>
        ))}
      </div>
    </div>
  )
}
