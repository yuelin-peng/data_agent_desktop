import React, { useState, useEffect } from 'react'
import { Database, Plus, Trash2, TestTube, Save, Server, Key, CheckCircle, XCircle, ChevronRight, Sparkles } from 'lucide-react'
import { Button } from '../components/ui/Button'
import { Input } from '../components/ui/Input'
import { Modal } from '../components/ui/Modal'
import { Card, CardContent } from '../components/ui/Card'
import { DbConnection, ConnectionTestResult, LlmProviderConfig } from '@shared/types'

export const SettingsPage: React.FC = () => {
  const [connections, setConnections] = useState<DbConnection[]>([])
  const [providers, setProviders] = useState<LlmProviderConfig[]>([])
  const [isDbModalOpen, setIsDbModalOpen] = useState(false)
  const [isLlmModalOpen, setIsLlmModalOpen] = useState(false)
  const [testResult, setTestResult] = useState<ConnectionTestResult | null>(null)
  const [isTesting, setIsTesting] = useState(false)

  const [dbForm, setDbForm] = useState({
    name: '',
    dbType: 'mysql' as DbConnection['dbType'],
    host: 'localhost',
    port: '3306',
    databaseName: '',
    username: '',
    password: ''
  })

  const [llmForm, setLlmForm] = useState({
    name: '',
    providerType: 'openai' as LlmProviderConfig['providerType'],
    baseUrl: '',
    modelName: 'gpt-4',
    apiKey: '',
    temperature: 0.7
  })

  useEffect(() => {
    loadConnections()
    loadProviders()
  }, [])

  const loadConnections = async () => {
    try {
      const list = await window.electron.db.listConnections()
      setConnections(list)
    } catch (err) {
      console.error('Failed to load connections:', err)
    }
  }

  const loadProviders = async () => {
    try {
      const list = await window.electron.llm.listProviders()
      setProviders(list)
    } catch (err) {
      console.error('Failed to load providers:', err)
    }
  }

  const handleTestConnection = async () => {
    setIsTesting(true)
    setTestResult(null)
    try {
      const result = await window.electron.db.testConnectionConfig(
        {
          name: dbForm.name || 'Test Connection',
          dbType: dbForm.dbType,
          host: dbForm.host,
          port: parseInt(dbForm.port) || 0,
          databaseName: dbForm.databaseName,
          username: dbForm.username
        },
        dbForm.password
      )
      setTestResult(result)
    } catch (err) {
      setTestResult({ success: false, message: String(err), latencyMs: 0 })
    } finally {
      setIsTesting(false)
    }
  }

  const handleSaveConnection = async () => {
    try {
      await window.electron.db.createConnection(
        {
          name: dbForm.name,
          dbType: dbForm.dbType,
          host: dbForm.host,
          port: parseInt(dbForm.port) || 0,
          databaseName: dbForm.databaseName,
          username: dbForm.username
        },
        dbForm.password
      )
      setIsDbModalOpen(false)
      setDbForm({ name: '', dbType: 'mysql', host: 'localhost', port: '3306', databaseName: '', username: '', password: '' })
      setTestResult(null)
      loadConnections()
    } catch (err) {
      alert('Failed to save connection: ' + err)
    }
  }

  const handleDeleteConnection = async (id: string) => {
    if (!confirm('Delete this connection?')) return
    try {
      await window.electron.db.deleteConnection(id)
      loadConnections()
    } catch (err) {
      console.error('Failed to delete connection:', err)
    }
  }

  const handleSaveProvider = async () => {
    try {
      await window.electron.llm.createProvider(
        {
          name: llmForm.name,
          providerType: llmForm.providerType,
          baseUrl: llmForm.baseUrl,
          modelName: llmForm.modelName,
          temperature: llmForm.temperature
        },
        llmForm.apiKey
      )
      setIsLlmModalOpen(false)
      setLlmForm({ name: '', providerType: 'openai', baseUrl: '', modelName: 'gpt-4', apiKey: '', temperature: 0.7 })
      loadProviders()
    } catch (err) {
      alert('Failed to save provider: ' + err)
    }
  }

  const handleDeleteProvider = async (id: string) => {
    if (!confirm('Delete this provider?')) return
    try {
      await window.electron.llm.deleteProvider(id)
      loadProviders()
    } catch (err) {
      console.error('Failed to delete provider:', err)
    }
  }

  const getDbIcon = (type: string) => {
    switch (type) {
      case 'mysql': return '🐬'
      case 'postgres': return '🐘'
      case 'sqlserver': return '📊'
      case 'sqlite': return '📁'
      default: return '🗄️'
    }
  }

  return (
    <div className="h-full overflow-y-auto p-8">
      <div className="mx-auto max-w-4xl">
        <h1 className="mb-8 text-3xl font-bold tracking-tight text-slate-900">Settings</h1>

        {/* Database Connections */}
        <section className="mb-12">
          <div className="mb-5 flex items-center justify-between">
            <div className="flex items-center gap-3">
              <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-primary-50">
                <Database className="text-primary-600" size={20} />
              </div>
              <div>
                <h2 className="text-lg font-semibold text-slate-800">Database Connections</h2>
                <p className="text-sm text-slate-400">Connect to your data sources</p>
              </div>
            </div>
            <Button onClick={() => setIsDbModalOpen(true)}>
              <Plus size={16} className="mr-2" />
              Add Connection
            </Button>
          </div>

          {connections.length === 0 ? (
            <Card className="border-dashed border-slate-200 bg-slate-50/50">
              <CardContent className="py-12 text-center">
                <Server size={40} className="mx-auto mb-4 text-slate-300" />
                <p className="text-slate-500">No database connections configured</p>
                <p className="mt-1 text-sm text-slate-400">Add a connection to start querying data</p>
              </CardContent>
            </Card>
          ) : (
            <div className="grid gap-3">
              {connections.map(conn => (
                <Card key={conn.id} hover className="group">
                  <CardContent className="py-4">
                    <div className="flex items-center justify-between">
                      <div className="flex items-center gap-4">
                        <span className="flex h-11 w-11 items-center justify-center rounded-2xl bg-slate-50 text-2xl">
                          {getDbIcon(conn.dbType)}
                        </span>
                        <div>
                          <h3 className="font-semibold text-slate-900">{conn.name}</h3>
                          <p className="text-sm text-slate-400">
                            {conn.dbType} · {conn.host}:{conn.port} · {conn.databaseName}
                          </p>
                        </div>
                      </div>
                      <Button
                        variant="ghost"
                        size="icon"
                        onClick={() => handleDeleteConnection(conn.id)}
                        className="opacity-0 group-hover:opacity-100"
                      >
                        <Trash2 size={16} className="text-slate-400 hover:text-red-500" />
                      </Button>
                    </div>
                  </CardContent>
                </Card>
              ))}
            </div>
          )}
        </section>

        {/* LLM Providers */}
        <section className="mb-12">
          <div className="mb-5 flex items-center justify-between">
            <div className="flex items-center gap-3">
              <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-primary-50">
                <Key className="text-primary-600" size={20} />
              </div>
              <div>
                <h2 className="text-lg font-semibold text-slate-800">LLM Providers</h2>
                <p className="text-sm text-slate-400">Configure AI models for SQL generation</p>
              </div>
            </div>
            <Button onClick={() => setIsLlmModalOpen(true)}>
              <Plus size={16} className="mr-2" />
              Add Provider
            </Button>
          </div>

          {providers.length === 0 ? (
            <Card className="border-dashed border-slate-200 bg-slate-50/50">
              <CardContent className="py-12 text-center">
                <Key size={40} className="mx-auto mb-4 text-slate-300" />
                <p className="text-slate-500">No LLM providers configured</p>
                <p className="mt-1 text-sm text-slate-400">Add a provider to generate SQL from natural language</p>
              </CardContent>
            </Card>
          ) : (
            <div className="grid gap-3">
              {providers.map(provider => (
                <Card key={provider.id} hover className="group">
                  <CardContent className="py-4">
                    <div className="flex items-center justify-between">
                      <div className="flex items-center gap-4">
                        <div className="flex h-11 w-11 items-center justify-center rounded-2xl bg-gradient-to-br from-primary-500 to-primary-700">
                          <Sparkles size={18} className="text-white" />
                        </div>
                        <div>
                          <h3 className="font-semibold text-slate-900">{provider.name}</h3>
                          <p className="text-sm text-slate-400">
                            {provider.providerType} · {provider.modelName}
                          </p>
                        </div>
                      </div>
                      <Button
                        variant="ghost"
                        size="icon"
                        onClick={() => handleDeleteProvider(provider.id)}
                        className="opacity-0 group-hover:opacity-100"
                      >
                        <Trash2 size={16} className="text-slate-400 hover:text-red-500" />
                      </Button>
                    </div>
                  </CardContent>
                </Card>
              ))}
            </div>
          )}
        </section>
      </div>

      {/* DB Modal */}
      <Modal isOpen={isDbModalOpen} onClose={() => { setIsDbModalOpen(false); setTestResult(null) }} title="Add Database Connection" size="lg">
        <div className="space-y-5 max-h-[70vh] overflow-y-auto pr-2">
          <Input
            label="Connection Name"
            value={dbForm.name}
            onChange={e => setDbForm({ ...dbForm, name: e.target.value })}
            placeholder="Production MySQL"
          />

          <div>
            <label className="mb-1.5 block text-sm font-medium text-slate-600">Database Type</label>
            <div className="relative">
              <select
                value={dbForm.dbType}
                onChange={e => setDbForm({ ...dbForm, dbType: e.target.value as DbConnection['dbType'] })}
                className="w-full rounded-xl border border-slate-200 bg-white px-4 py-2.5 text-sm text-slate-800 focus:border-primary-300 focus:ring-4 focus:ring-primary-500/10 focus:outline-none"
              >
                <option value="mysql">MySQL</option>
                <option value="postgres">PostgreSQL</option>
                <option value="sqlserver">SQL Server</option>
                <option value="sqlite">SQLite</option>
              </select>
            </div>
          </div>

          {dbForm.dbType !== 'sqlite' && (
            <>
              <div className="grid grid-cols-3 gap-3">
                <div className="col-span-2">
                  <Input label="Host" value={dbForm.host} onChange={e => setDbForm({ ...dbForm, host: e.target.value })} placeholder="localhost" />
                </div>
                <Input label="Port" type="number" value={dbForm.port} onChange={e => setDbForm({ ...dbForm, port: e.target.value })} />
              </div>
              <Input label="Database Name" value={dbForm.databaseName} onChange={e => setDbForm({ ...dbForm, databaseName: e.target.value })} placeholder="my_database" />
              <div className="grid grid-cols-2 gap-3">
                <Input label="Username" value={dbForm.username} onChange={e => setDbForm({ ...dbForm, username: e.target.value })} placeholder="root" />
                <Input label="Password" type="password" value={dbForm.password} onChange={e => setDbForm({ ...dbForm, password: e.target.value })} placeholder="••••••••" />
              </div>
            </>
          )}

          {dbForm.dbType === 'sqlite' && (
            <Input label="Database File Path" value={dbForm.databaseName} onChange={e => setDbForm({ ...dbForm, databaseName: e.target.value })} placeholder="/path/to/database.sqlite" />
          )}

          {dbForm.dbType === 'sqlite' && (
            <Input label="Database File Path" value={dbForm.databaseName} onChange={e => setDbForm({ ...dbForm, databaseName: e.target.value })} placeholder="/path/to/database.sqlite" />
          )}

          {testResult && (
            <div className={`flex items-center gap-2.5 rounded-xl p-3.5 ${testResult.success ? 'bg-emerald-50 text-emerald-700' : 'bg-red-50 text-red-700'}`}>
              {testResult.success ? <CheckCircle size={18} /> : <XCircle size={18} />}
              <span className="text-sm font-medium">{testResult.message} {testResult.latencyMs > 0 && `(${testResult.latencyMs}ms)`}</span>
            </div>
          )}

          <div className="flex justify-end gap-2 pt-2">
            <Button variant="secondary" onClick={() => { setIsDbModalOpen(false); setTestResult(null) }}>Cancel</Button>
            <Button variant="outline" onClick={handleTestConnection} disabled={isTesting || !dbForm.host || !dbForm.databaseName}>
              <TestTube size={14} className="mr-2" />
              {isTesting ? 'Testing...' : 'Test Connection'}
            </Button>
            <Button onClick={handleSaveConnection} disabled={!dbForm.name || !dbForm.databaseName}>
              <Save size={14} className="mr-2" />
              Save
            </Button>
          </div>
        </div>
      </Modal>

      {/* LLM Modal */}
      <Modal isOpen={isLlmModalOpen} onClose={() => setIsLlmModalOpen(false)} title="Add LLM Provider" size="lg">
        <div className="space-y-5">
          <Input label="Provider Name" value={llmForm.name} onChange={e => setLlmForm({ ...llmForm, name: e.target.value })} placeholder="OpenAI GPT-4" />

          <div>
            <label className="mb-1.5 block text-sm font-medium text-slate-600">Provider Type</label>
            <div className="relative">
              <select
                value={llmForm.providerType}
                onChange={e => {
                  const type = e.target.value as LlmProviderConfig['providerType']
                  const defaults: Record<string, { baseUrl: string; modelName: string }> = {
                    openai: { baseUrl: 'https://api.openai.com/v1', modelName: 'gpt-4' },
                    anthropic: { baseUrl: '', modelName: 'claude-3-opus-20240229' },
                    ollama: { baseUrl: 'http://localhost:11434', modelName: 'llama2' },
                    deepseek: { baseUrl: 'https://api.deepseek.com/v1', modelName: 'deepseek-chat' },
                    kimi: { baseUrl: 'https://api.moonshot.cn/v1', modelName: 'moonshot-v1-8k' },
                    custom: { baseUrl: '', modelName: '' }
                  }
                  setLlmForm({
                    ...llmForm,
                    providerType: type,
                    baseUrl: defaults[type]?.baseUrl ?? '',
                    modelName: defaults[type]?.modelName ?? ''
                  })
                }}
                className="w-full rounded-xl border border-slate-200 bg-white px-4 py-2.5 text-sm text-slate-800 focus:border-primary-300 focus:ring-4 focus:ring-primary-500/10 focus:outline-none"
              >
                <option value="openai">OpenAI</option>
                <option value="anthropic">Anthropic</option>
                <option value="ollama">Ollama</option>
                <option value="deepseek">DeepSeek</option>
                <option value="kimi">Kimi (Moonshot)</option>
                <option value="custom">Custom (OpenAI-compatible)</option>
              </select>
            </div>
          </div>

          <Input
            label={llmForm.providerType === 'custom' ? 'Base URL (required)' : 'Base URL (optional)'}
            value={llmForm.baseUrl}
            onChange={e => setLlmForm({ ...llmForm, baseUrl: e.target.value })}
            placeholder={llmForm.providerType === 'custom' ? 'https://api.example.com/v1' : 'https://api.openai.com/v1'}
          />
          <Input label="Model Name" value={llmForm.modelName} onChange={e => setLlmForm({ ...llmForm, modelName: e.target.value })} placeholder="gpt-4" />
          <Input label="API Key" type="password" value={llmForm.apiKey} onChange={e => setLlmForm({ ...llmForm, apiKey: e.target.value })} placeholder="sk-..." />

          <div>
            <label className="mb-2 block text-sm font-medium text-slate-600">
              Temperature: <span className="font-semibold text-slate-800">{llmForm.temperature}</span>
            </label>
            <input
              type="range"
              min="0"
              max="2"
              step="0.1"
              value={llmForm.temperature}
              onChange={e => setLlmForm({ ...llmForm, temperature: parseFloat(e.target.value) })}
              className="w-full accent-primary-600"
            />
            <div className="flex justify-between text-xs text-slate-400 mt-1.5">
              <span>Precise (0)</span>
              <span>Balanced (1)</span>
              <span>Creative (2)</span>
            </div>
          </div>

          <div className="flex justify-end gap-2 pt-2">
            <Button variant="secondary" onClick={() => setIsLlmModalOpen(false)}>Cancel</Button>
            <Button onClick={handleSaveProvider} disabled={!llmForm.name || !llmForm.apiKey || (llmForm.providerType === 'custom' && !llmForm.baseUrl)}>
              <Save size={14} className="mr-2" />
              Save Provider
            </Button>
          </div>
        </div>
      </Modal>
    </div>
  )
}

export default SettingsPage
