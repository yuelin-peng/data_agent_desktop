import { useState } from 'react'
import { useConnectionStore } from '../stores/connectionStore'

export default function ConnectionSettings() {
  const { connections, addConnection, removeConnection, setActiveConnection } = useConnectionStore()
  const [form, setForm] = useState({
    name: '',
    dbType: 'mysql',
    host: '',
    port: '',
    databaseName: '',
    username: '',
    password: '',
  })

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    addConnection({
      id: Date.now().toString(),
      name: form.name,
      dbType: form.dbType,
      host: form.host,
      port: form.port ? parseInt(form.port) : undefined,
      databaseName: form.databaseName,
      username: form.username,
    })
    setForm({ name: '', dbType: 'mysql', host: '', port: '', databaseName: '', username: '', password: '' })
  }

  return (
    <div className="p-6">
      <h2 className="text-xl font-bold mb-4">Database Connections</h2>
      
      <form onSubmit={handleSubmit} className="mb-6 space-y-4">
        <div className="grid grid-cols-2 gap-4">
          <input
            type="text"
            placeholder="Connection Name"
            value={form.name}
            onChange={(e) => setForm({ ...form, name: e.target.value })}
            className="border rounded px-3 py-2"
          />
          <select
            value={form.dbType}
            onChange={(e) => setForm({ ...form, dbType: e.target.value })}
            className="border rounded px-3 py-2"
          >
            <option value="mysql">MySQL</option>
            <option value="postgres">PostgreSQL</option>
            <option value="sqlserver">SQL Server</option>
            <option value="sqlite">SQLite</option>
          </select>
          <input
            type="text"
            placeholder="Host / File Path"
            value={form.host}
            onChange={(e) => setForm({ ...form, host: e.target.value })}
            className="border rounded px-3 py-2"
          />
          <input
            type="text"
            placeholder="Port"
            value={form.port}
            onChange={(e) => setForm({ ...form, port: e.target.value })}
            className="border rounded px-3 py-2"
          />
          <input
            type="text"
            placeholder="Database Name"
            value={form.databaseName}
            onChange={(e) => setForm({ ...form, databaseName: e.target.value })}
            className="border rounded px-3 py-2"
          />
          <input
            type="text"
            placeholder="Username"
            value={form.username}
            onChange={(e) => setForm({ ...form, username: e.target.value })}
            className="border rounded px-3 py-2"
          />
        </div>
        <button type="submit" className="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700">
          Add Connection
        </button>
      </form>

      <div className="space-y-2">
        {connections.map((conn) => (
          <div key={conn.id} className="flex items-center justify-between border rounded p-3">
            <div>
              <span className="font-medium">{conn.name}</span>
              <span className="text-gray-500 text-sm ml-2">({conn.dbType})</span>
            </div>
            <div className="space-x-2">
              <button
                onClick={() => setActiveConnection(conn)}
                className="text-blue-600 hover:underline"
              >
                Connect
              </button>
              <button
                onClick={() => removeConnection(conn.id)}
                className="text-red-600 hover:underline"
              >
                Delete
              </button>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}
