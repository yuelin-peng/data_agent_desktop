import { useState } from 'react'
import { useKnowledgeStore } from '../stores/knowledgeStore'

export default function AliasManager() {
  const { aliases, addAlias } = useKnowledgeStore()
  const [form, setForm] = useState({ tableName: '', columnName: '', alias: '' })

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    addAlias({ id: Date.now().toString(), ...form })
    setForm({ tableName: '', columnName: '', alias: '' })
  }

  return (
    <div className="p-6">
      <h2 className="text-xl font-bold mb-4">Field Aliases</h2>
      
      <form onSubmit={handleSubmit} className="mb-6 space-y-4">
        <div className="grid grid-cols-3 gap-4">
          <input
            type="text"
            placeholder="Table Name"
            value={form.tableName}
            onChange={(e) => setForm({ ...form, tableName: e.target.value })}
            className="border rounded px-3 py-2"
          />
          <input
            type="text"
            placeholder="Column Name"
            value={form.columnName}
            onChange={(e) => setForm({ ...form, columnName: e.target.value })}
            className="border rounded px-3 py-2"
          />
          <input
            type="text"
            placeholder="Business Alias"
            value={form.alias}
            onChange={(e) => setForm({ ...form, alias: e.target.value })}
            className="border rounded px-3 py-2"
          />
        </div>
        <button type="submit" className="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700">
          Add Alias
        </button>
      </form>

      <div className="space-y-2">
        {aliases.map((alias) => (
          <div key={alias.id} className="border rounded p-3 flex justify-between">
            <span className="font-mono text-sm">{alias.tableName}.{alias.columnName}</span>
            <span className="text-gray-600">→</span>
            <span className="font-medium">{alias.alias}</span>
          </div>
        ))}
      </div>
    </div>
  )
}
