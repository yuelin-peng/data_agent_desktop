import React, { useState, useEffect } from 'react'
import { LayoutDashboard, Plus, Edit2, Trash2, Pin, BarChart3 } from 'lucide-react'
import { Button } from '../components/ui/Button'
import { Input } from '../components/ui/Input'
import { Modal } from '../components/ui/Modal'
import { Card, CardHeader, CardTitle, CardContent } from '../components/ui/Card'
import { DashboardType } from '@shared/types'

export const DashboardPage: React.FC = () => {
  const [dashboards, setDashboards] = useState<DashboardType[]>([])
  const [activeDashboard, setActiveDashboard] = useState<string | null>(null)
  const [isCreateModalOpen, setIsCreateModalOpen] = useState(false)
  const [newDashboardName, setNewDashboardName] = useState('')
  const [editingId, setEditingId] = useState<string | null>(null)
  const [editName, setEditName] = useState('')

  useEffect(() => {
    loadDashboards()
  }, [])

  const loadDashboards = async () => {
    const list = await window.electron.dashboard.listDashboards()
    setDashboards(list)
    if (list.length > 0 && !activeDashboard) {
      setActiveDashboard(list[0].id)
    }
  }

  const handleCreate = async () => {
    if (!newDashboardName.trim()) return
    await window.electron.dashboard.createDashboard(newDashboardName)
    setIsCreateModalOpen(false)
    setNewDashboardName('')
    loadDashboards()
  }

  const handleRename = async (id: string) => {
    if (!editName.trim()) return
    await window.electron.dashboard.renameDashboard(id, editName)
    setEditingId(null)
    loadDashboards()
  }

  const handleDelete = async (id: string) => {
    await window.electron.dashboard.deleteDashboard(id)
    if (activeDashboard === id) setActiveDashboard(null)
    loadDashboards()
  }

  return (
    <div className="flex h-full">
      {/* Sidebar */}
      <div className="w-64 shrink-0 border-r border-slate-100 bg-white p-4">
        <div className="mb-5 flex items-center justify-between px-1">
          <h2 className="text-sm font-semibold uppercase tracking-wider text-slate-400">Dashboards</h2>
          <Button size="icon" variant="ghost" onClick={() => setIsCreateModalOpen(true)} className="h-7 w-7">
            <Plus size={16} />
          </Button>
        </div>
        <div className="space-y-1">
          {dashboards.map(dashboard => (
            <div
              key={dashboard.id}
              className={`group flex items-center justify-between rounded-xl px-3 py-2.5 cursor-pointer transition-all duration-150 ${
                activeDashboard === dashboard.id
                  ? 'bg-primary-50 text-primary-700 shadow-soft'
                  : 'text-slate-600 hover:bg-slate-50'
              }`}
              onClick={() => setActiveDashboard(dashboard.id)}
            >
              {editingId === dashboard.id ? (
                <Input
                  value={editName}
                  onChange={e => setEditName(e.target.value)}
                  onKeyDown={e => e.key === 'Enter' && handleRename(dashboard.id)}
                  onBlur={() => handleRename(dashboard.id)}
                  autoFocus
                  className="h-7 py-1 text-sm"
                />
              ) : (
                <>
                  <span className="text-sm font-medium truncate">{dashboard.name}</span>
                  <div className="flex gap-0.5 opacity-0 transition-opacity group-hover:opacity-100">
                    <Button
                      size="icon"
                      variant="ghost"
                      className="h-6 w-6"
                      onClick={e => {
                        e.stopPropagation()
                        setEditingId(dashboard.id)
                        setEditName(dashboard.name)
                      }}
                    >
                      <Edit2 size={12} />
                    </Button>
                    <Button
                      size="icon"
                      variant="ghost"
                      className="h-6 w-6"
                      onClick={e => {
                        e.stopPropagation()
                        handleDelete(dashboard.id)
                      }}
                    >
                      <Trash2 size={12} />
                    </Button>
                  </div>
                </>
              )}
            </div>
          ))}
        </div>
      </div>

      {/* Canvas */}
      <div className="flex-1 overflow-auto bg-surface-secondary p-8">
        {activeDashboard ? (
          <DashboardCanvas dashboardId={activeDashboard} />
        ) : (
          <div className="flex h-full flex-col items-center justify-center text-slate-400">
            <div className="mb-6 flex h-16 w-16 items-center justify-center rounded-3xl bg-slate-50">
              <LayoutDashboard size={28} className="text-slate-300" />
            </div>
            <p className="text-lg font-medium text-slate-600">Select or create a dashboard</p>
            <p className="mt-1 text-sm text-slate-400">Pin queries from Chat to build your dashboard</p>
          </div>
        )}
      </div>

      <Modal isOpen={isCreateModalOpen} onClose={() => setIsCreateModalOpen(false)} title="Create Dashboard">
        <div className="space-y-4">
          <Input
            label="Name"
            value={newDashboardName}
            onChange={e => setNewDashboardName(e.target.value)}
            placeholder="Executive Sales Review"
            onKeyDown={e => e.key === 'Enter' && handleCreate()}
          />
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setIsCreateModalOpen(false)}>Cancel</Button>
            <Button onClick={handleCreate}>Create</Button>
          </div>
        </div>
      </Modal>
    </div>
  )
}

const DashboardCanvas: React.FC<{ dashboardId: string }> = ({ dashboardId }) => {
  const [dashboard, setDashboard] = useState<{ dashboard: DashboardType; widgets: any[] } | null>(null)

  useEffect(() => {
    loadDashboard()
  }, [dashboardId])

  const loadDashboard = async () => {
    const data = await window.electron.dashboard.getDashboard(dashboardId)
    setDashboard(data)
  }

  if (!dashboard) return null

  return (
    <div>
      <h1 className="mb-6 text-2xl font-bold tracking-tight text-slate-900">{dashboard.dashboard.name}</h1>
      {dashboard.widgets.length === 0 ? (
        <div className="flex h-96 flex-col items-center justify-center rounded-3xl border-2 border-dashed border-slate-200 bg-white">
          <div className="mb-4 flex h-14 w-14 items-center justify-center rounded-2xl bg-slate-50">
            <BarChart3 size={24} className="text-slate-300" />
          </div>
          <p className="text-slate-500 font-medium">No widgets yet</p>
          <p className="mt-1 text-sm text-slate-400">Pin queries from the Chat tab to add widgets</p>
        </div>
      ) : (
        <div className="grid gap-5 md:grid-cols-2 lg:grid-cols-3">
          {dashboard.widgets.map(widget => (
            <Card key={widget.id} hover>
              <CardHeader>
                <CardTitle>{widget.title}</CardTitle>
              </CardHeader>
              <CardContent>
                <p className="text-sm text-slate-500">View: {widget.viewMode}</p>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  )
}

export default DashboardPage
