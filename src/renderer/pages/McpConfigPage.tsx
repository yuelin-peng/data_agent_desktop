import React, { useState, useEffect } from 'react'
import { Server, Plus, Trash2, RefreshCw, Activity, Plug } from 'lucide-react'
import { Button } from '../components/ui/Button'
import { Input } from '../components/ui/Input'
import { Modal } from '../components/ui/Modal'
import { Card, CardHeader, CardTitle, CardContent } from '../components/ui/Card'
import { McpServerState, McpServerConfig } from '@shared/types'

export const McpConfigPage: React.FC = () => {
  const [servers, setServers] = useState<McpServerState[]>([])
  const [isAddModalOpen, setIsAddModalOpen] = useState(false)
  const [newServer, setNewServer] = useState<Partial<McpServerConfig>>({
    transportType: 'stdio',
    args: [],
    env: {}
  })

  useEffect(() => {
    loadServers()
    const unsubscribe = window.electron.mcp.onStatusChange((serverId, status, error) => {
      setServers(prev => prev.map(s =>
        s.id === serverId ? { ...s, status, lastError: error } : s
      ))
    })
    return unsubscribe
  }, [])

  const loadServers = async () => {
    const list = await window.electron.mcp.listServers()
    setServers(list)
  }

  const handleAdd = async () => {
    if (!newServer.name || !newServer.command) return
    await window.electron.mcp.addServer(newServer as McpServerConfig)
    setIsAddModalOpen(false)
    setNewServer({ transportType: 'stdio', args: [], env: {} })
    loadServers()
  }

  const handleDelete = async (id: string) => {
    await window.electron.mcp.deleteServer(id)
    loadServers()
  }

  const getStatusBadge = (status: string) => {
    switch (status) {
      case 'connected': return { color: 'bg-emerald-50 text-emerald-700 border-emerald-200', dot: 'bg-emerald-500' }
      case 'error': return { color: 'bg-red-50 text-red-700 border-red-200', dot: 'bg-red-500' }
      default: return { color: 'bg-slate-50 text-slate-600 border-slate-200', dot: 'bg-slate-400' }
    }
  }

  return (
    <div className="h-full overflow-y-auto p-8">
      <div className="mx-auto max-w-4xl">
        <div className="mb-8 flex items-center justify-between">
          <div>
            <h1 className="text-3xl font-bold tracking-tight text-slate-900">MCP Configuration</h1>
            <p className="mt-1 text-sm text-slate-400">Manage Model Context Protocol servers for enhanced context</p>
          </div>
          <Button onClick={() => setIsAddModalOpen(true)}>
            <Plus size={16} className="mr-2" />
            Add Server
          </Button>
        </div>

        <div className="grid gap-4">
          {servers.length === 0 && (
            <div className="flex flex-col items-center justify-center rounded-3xl border-2 border-dashed border-slate-200 bg-white py-16">
              <div className="mb-4 flex h-14 w-14 items-center justify-center rounded-2xl bg-slate-50">
                <Plug size={24} className="text-slate-300" />
              </div>
              <p className="text-slate-500 font-medium">No MCP servers configured</p>
              <p className="mt-1 text-sm text-slate-400">Add a server to enable context augmentation</p>
            </div>
          )}
          {servers.map(server => {
            const status = getStatusBadge(server.status)
            return (
              <Card key={server.id} hover className="group">
                <CardHeader>
                  <div className="flex items-center justify-between">
                    <div className="flex items-center gap-3">
                      <span className={`badge border ${status.color}`}>
                        <span className={`mr-1.5 h-1.5 w-1.5 rounded-full ${status.dot}`} />
                        {server.status}
                      </span>
                      <CardTitle>{server.name}</CardTitle>
                    </div>
                    <div className="flex items-center gap-1">
                      <Button variant="ghost" size="icon" onClick={loadServers}>
                        <RefreshCw size={15} />
                      </Button>
                      <Button variant="ghost" size="icon" onClick={() => handleDelete(server.id)} className="opacity-0 group-hover:opacity-100 transition-opacity">
                        <Trash2 size={15} />
                      </Button>
                    </div>
                  </div>
                </CardHeader>
                <CardContent>
                  <div className="space-y-1.5 text-sm text-slate-500">
                    <div className="flex items-center gap-2">
                      <Activity size={14} className="text-slate-400" />
                      <span>Transport: <span className="font-medium text-slate-700">{server.transportType}</span></span>
                    </div>
                    <div className="flex items-center gap-2">
                      <Server size={14} className="text-slate-400" />
                      <span>Command: <span className="font-medium text-slate-700 font-mono text-xs">{server.command}</span></span>
                    </div>
                    {server.lastError && (
                      <div className="mt-3 rounded-xl bg-red-50 px-4 py-3 text-sm text-red-600">
                        {server.lastError}
                      </div>
                    )}
                  </div>
                </CardContent>
              </Card>
            )
          })}
        </div>
      </div>

      <Modal isOpen={isAddModalOpen} onClose={() => setIsAddModalOpen(false)} title="Add MCP Server" size="lg">
        <div className="space-y-5">
          <Input label="Name" value={newServer.name || ''} onChange={e => setNewServer({ ...newServer, name: e.target.value })} placeholder="My MCP Server" />
          <div>
            <label className="mb-1.5 block text-sm font-medium text-slate-600">Transport Type</label>
            <div className="relative">
              <select
                value={newServer.transportType}
                onChange={e => setNewServer({ ...newServer, transportType: e.target.value as 'stdio' | 'sse' })}
                className="w-full rounded-xl border border-slate-200 bg-white px-4 py-2.5 text-sm text-slate-800 focus:border-primary-300 focus:ring-4 focus:ring-primary-500/10 focus:outline-none"
              >
                <option value="stdio">Stdio</option>
                <option value="sse">SSE</option>
              </select>
            </div>
          </div>
          {newServer.transportType === 'stdio' ? (
            <>
              <Input label="Command" value={newServer.command || ''} onChange={e => setNewServer({ ...newServer, command: e.target.value })} placeholder="/path/to/server" />
              <Input label="Arguments (comma-separated)" value={newServer.args?.join(',') || ''} onChange={e => setNewServer({ ...newServer, args: e.target.value.split(',').map(s => s.trim()).filter(Boolean) })} placeholder="--arg1, --arg2" />
            </>
          ) : (
            <Input label="SSE URL" value={newServer.sseUrl || ''} onChange={e => setNewServer({ ...newServer, sseUrl: e.target.value })} placeholder="https://example.com/events" />
          )}
          <div className="flex justify-end gap-2 pt-2">
            <Button variant="secondary" onClick={() => setIsAddModalOpen(false)}>Cancel</Button>
            <Button onClick={handleAdd}>Add Server</Button>
          </div>
        </div>
      </Modal>
    </div>
  )
}

export default McpConfigPage
