import { useState, useEffect } from 'react'
import { useConnectionStore } from '../stores/connectionStore'
import * as App from '../lib/bindings'

export default function ConnectionSettings() {
  const { connections, setConnections, activeConnection, setActiveConnection } = useConnectionStore()
  const [isLoading, setIsLoading] = useState(false)
  const [testResult, setTestResult] = useState<{ message: string; success: boolean } | null>(null)
  const [form, setForm] = useState({
    name: '',
    dbType: 'mysql',
    host: '',
    port: '',
    databaseName: '',
    username: '',
    password: '',
  })

  useEffect(() => {
    loadConnections()
  }, [])

  const loadConnections = async () => {
    try {
      const list = await App.ConnectionList()
      setConnections(list)
    } catch (err: any) {
      console.error('Failed to load connections:', err)
      alert(err.message)
    }
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setIsLoading(true)
    try {
      const newConn = await App.ConnectionCreate({
        name: form.name,
        dbType: form.dbType,
        host: form.host,
        port: form.port ? parseInt(form.port) : undefined,
        databaseName: form.databaseName,
        username: form.username,
        password: form.password,
      } as any)
      setConnections([...connections, newConn])
      setForm({ name: '', dbType: 'mysql', host: '', port: '', databaseName: '', username: '', password: '' })
    } catch (err: any) {
      alert('Failed to create connection: ' + err.message)
    } finally {
      setIsLoading(false)
    }
  }

  const handleTest = async () => {
    setTestResult(null)
    setIsLoading(true)
    try {
      const result = await App.ConnectionTest({
        name: form.name,
        dbType: form.dbType,
        host: form.host,
        port: form.port ? parseInt(form.port) : undefined,
        databaseName: form.databaseName,
        username: form.username,
        password: form.password,
      } as any)
      setTestResult({ message: result.message, success: result.success })
    } catch (err: any) {
      setTestResult({ message: err.message, success: false })
    } finally {
      setIsLoading(false)
    }
  }

  const handleDelete = async (id: string) => {
    try {
      await App.ConnectionDelete(id)
      setConnections(connections.filter((c) => c.id !== id))
      if (activeConnection?.id === id) {
        setActiveConnection(null)
      }
    } catch (err: any) {
      alert('Failed to delete connection: ' + err.message)
    }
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
            required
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
            required
          />
          <input
            type="text"
            placeholder="Username"
            value={form.username}
            onChange={(e) => setForm({ ...form, username: e.target.value })}
            className="border rounded px-3 py-2"
          />
          <input
            type="password"
            placeholder="Password"
            value={form.password}
            onChange={(e) => setForm({ ...form, password: e.target.value })}
            className="border rounded px-3 py-2"
          />
        </div>
        <div className="flex gap-2">
          <button
            type="button"
            onClick={handleTest}
            disabled={isLoading}
            className="bg-gray-600 text-white px-4 py-2 rounded hover:bg-gray-700 disabled:opacity-50"
          >
            Test Connection
          </button>
          <button
            type="submit"
            disabled={isLoading}
            className="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700 disabled:opacity-50"
          >
            Add Connection
          </button>
        </div>
        {testResult && (
          <div className={`text-sm ${testResult.success ? 'text-green-600' : 'text-red-600'}`}>
            {testResult.message}
          </div>
        )}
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
                className={`hover:underline ${activeConnection?.id === conn.id ? 'text-green-600 font-bold' : 'text-blue-600'}`}
              >
                {activeConnection?.id === conn.id ? 'Active' : 'Connect'}
              </button>
              <button
                onClick={() => handleDelete(conn.id)}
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
