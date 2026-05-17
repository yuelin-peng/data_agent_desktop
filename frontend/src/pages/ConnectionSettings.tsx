import { useState } from 'react'
import { useConnectionStore } from '../stores/connectionStore'

export default function ConnectionSettings() {
  const {
    connections,
    addConnection,
    removeConnection,
    setActiveConnection,
    testConnection,
    testResult,
    isTesting,
  } = useConnectionStore()

  const [form, setForm] = useState({
    name: '',
    dbType: 'mysql',
    host: '',
    port: '',
    databaseName: '',
    username: '',
    password: '',
  })
  const [showPassword, setShowPassword] = useState(false)

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    if (!form.name.trim() || !form.host.trim()) return

    addConnection({
      id: Date.now().toString(),
      name: form.name,
      dbType: form.dbType,
      host: form.host,
      port: form.port ? parseInt(form.port) : undefined,
      databaseName: form.databaseName,
      username: form.username,
      password: form.password,
    })
    setForm({
      name: '',
      dbType: 'mysql',
      host: '',
      port: '',
      databaseName: '',
      username: '',
      password: '',
    })
  }

  const handleTest = async () => {
    if (!form.host.trim()) return
    await testConnection({
      id: 'test',
      name: form.name || 'Test Connection',
      dbType: form.dbType,
      host: form.host,
      port: form.port ? parseInt(form.port) : undefined,
      databaseName: form.databaseName,
      username: form.username,
      password: form.password,
    })
  }

  const getDbTypeDefaultPort = (dbType: string) => {
    switch (dbType) {
      case 'mysql':
        return '3306'
      case 'postgres':
        return '5432'
      case 'sqlserver':
        return '1433'
      case 'sqlite':
        return ''
      default:
        return ''
    }
  }

  return (
    <div className="p-6 max-w-4xl mx-auto">
      <h2 className="text-xl font-bold mb-4">Database Connections</h2>

      <form onSubmit={handleSubmit} className="mb-6 space-y-4">
        <div className="grid grid-cols-2 gap-4">
          <input
            type="text"
            placeholder="Connection Name *"
            value={form.name}
            onChange={(e) => setForm({ ...form, name: e.target.value })}
            className="border rounded px-3 py-2"
            required
          />
          <select
            value={form.dbType}
            onChange={(e) => {
              const dbType = e.target.value
              setForm({
                ...form,
                dbType,
                port: getDbTypeDefaultPort(dbType),
              })
            }}
            className="border rounded px-3 py-2"
          >
            <option value="mysql">MySQL</option>
            <option value="postgres">PostgreSQL</option>
            <option value="sqlserver">SQL Server</option>
            <option value="sqlite">SQLite</option>
          </select>
          <input
            type="text"
            placeholder={form.dbType === 'sqlite' ? 'File Path *' : 'Host *'}
            value={form.host}
            onChange={(e) => setForm({ ...form, host: e.target.value })}
            className="border rounded px-3 py-2"
            required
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
          <div className="relative col-span-2">
            <input
              type={showPassword ? 'text' : 'password'}
              placeholder="Password"
              value={form.password}
              onChange={(e) => setForm({ ...form, password: e.target.value })}
              className="w-full border rounded px-3 py-2 pr-20"
            />
            <button
              type="button"
              onClick={() => setShowPassword(!showPassword)}
              className="absolute right-2 top-1/2 -translate-y-1/2 text-xs text-blue-600 hover:underline"
            >
              {showPassword ? 'Hide' : 'Show'}
            </button>
          </div>
        </div>

        {/* Test Connection Result */}
        {testResult && (
          <div
            className={`rounded-lg p-3 flex items-start gap-2 ${
              testResult.success
                ? 'bg-green-50 border border-green-200'
                : 'bg-red-50 border border-red-200'
            }`}
          >
            {testResult.success ? (
              <svg
                className="w-5 h-5 text-green-500 flex-shrink-0 mt-0.5"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
              >
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={2}
                  d="M5 13l4 4L19 7"
                />
              </svg>
            ) : (
              <svg
                className="w-5 h-5 text-red-500 flex-shrink-0 mt-0.5"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
              >
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={2}
                  d="M6 18L18 6M6 6l12 12"
                />
              </svg>
            )}
            <div>
              <div
                className={`text-sm font-medium ${
                  testResult.success ? 'text-green-800' : 'text-red-800'
                }`}
              >
                {testResult.success ? 'Connection successful' : 'Connection failed'}
              </div>
              <div
                className={`text-sm ${
                  testResult.success ? 'text-green-700' : 'text-red-700'
                }`}
              >
                {testResult.message}
                {testResult.success && testResult.latencyMs > 0 && (
                  <span className="ml-2">({testResult.latencyMs}ms)</span>
                )}
              </div>
            </div>
          </div>
        )}

        {/* Action Buttons */}
        <div className="flex gap-3">
          <button
            type="button"
            onClick={handleTest}
            disabled={isTesting || !form.host.trim()}
            className={`px-4 py-2 rounded text-sm font-medium transition-colors ${
              isTesting || !form.host.trim()
                ? 'bg-gray-100 text-gray-400 cursor-not-allowed'
                : 'bg-gray-600 text-white hover:bg-gray-700'
            }`}
          >
            {isTesting ? (
              <span className="flex items-center gap-2">
                <svg
                  className="animate-spin h-4 w-4"
                  fill="none"
                  viewBox="0 0 24 24"
                >
                  <circle
                    className="opacity-25"
                    cx="12"
                    cy="12"
                    r="10"
                    stroke="currentColor"
                    strokeWidth="4"
                  />
                  <path
                    className="opacity-75"
                    fill="currentColor"
                    d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                  />
                </svg>
                Testing...
              </span>
            ) : (
              'Test Connection'
            )}
          </button>

          <button
            type="submit"
            disabled={!form.name.trim() || !form.host.trim()}
            className={`px-4 py-2 rounded text-sm font-medium transition-colors ${
              !form.name.trim() || !form.host.trim()
                ? 'bg-blue-300 text-white cursor-not-allowed'
                : 'bg-blue-600 text-white hover:bg-blue-700'
            }`}
          >
            Save Connection
          </button>
        </div>
      </form>

      {/* Saved Connections */}
      <div className="space-y-2">
        <h3 className="text-sm font-medium text-gray-700 mb-2">
          Saved Connections ({connections.length})
        </h3>
        {connections.length === 0 ? (
          <div className="text-center py-8 text-gray-400 border rounded-lg">
            <svg
              className="w-10 h-10 mx-auto mb-2"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
            >
              <path
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth={1.5}
                d="M4 7v10c0 2.21 3.582 4 8 4s8-1.79 8-4V7M4 7c0 2.21 3.582 4 8 4s8-1.79 8-4M4 7c0-2.21 3.582-4 8-4s8 1.79 8 4"
              />
            </svg>
            <p>No connections saved yet</p>
          </div>
        ) : (
          connections.map((conn) => (
            <div
              key={conn.id}
              className="flex items-center justify-between border rounded p-3 hover:bg-gray-50"
            >
              <div className="flex items-center gap-3">
                <div
                  className={`w-2 h-2 rounded-full ${
                    conn.dbType === 'mysql'
                      ? 'bg-blue-500'
                      : conn.dbType === 'postgres'
                      ? 'bg-indigo-500'
                      : conn.dbType === 'sqlserver'
                      ? 'bg-red-500'
                      : 'bg-gray-500'
                  }`}
                />
                <div>
                  <span className="font-medium">{conn.name}</span>
                  <span className="text-gray-500 text-sm ml-2">
                    ({conn.dbType})
                  </span>
                  <div className="text-xs text-gray-400">
                    {conn.host}
                    {conn.port ? `:${conn.port}` : ''}
                    {conn.databaseName ? ` / ${conn.databaseName}` : ''}
                  </div>
                </div>
              </div>
              <div className="space-x-2">
                <button
                  onClick={() => setActiveConnection(conn)}
                  className="text-sm text-blue-600 hover:underline"
                >
                  Connect
                </button>
                <button
                  onClick={() => removeConnection(conn.id)}
                  className="text-sm text-red-600 hover:underline"
                >
                  Delete
                </button>
              </div>
            </div>
          ))
        )}
      </div>
    </div>
  )
}
