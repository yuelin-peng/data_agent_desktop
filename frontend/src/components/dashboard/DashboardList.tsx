import React, { useState, useEffect } from 'react'
import { useDashboardStore } from '../../stores/dashboardStore'
import { LayoutDashboard, Plus, Trash2 } from 'lucide-react'
import * as App from '../../lib/bindings'

interface DashboardListProps {
  connectionId?: string
  onSelectDashboard: (dashboardId: string) => void
}

export const DashboardList: React.FC<DashboardListProps> = ({ connectionId, onSelectDashboard }) => {
  const { dashboards, setDashboards, removeDashboard } = useDashboardStore()
  const [showCreateModal, setShowCreateModal] = useState(false)
  const [newName, setNewName] = useState('')

  useEffect(() => {
    if (!connectionId) return
    const loadDashboards = async () => {
      try {
        const list = await App.ListDashboards(connectionId)
        // Go struct has PascalCase fields (ID, Name) — map to camelCase for UI
        const mapped = (list || []).map((d: any) => ({
          id: d.ID,
          name: d.Name,
          description: d.Description,
        }))
        setDashboards(mapped)
      } catch (err) {
        console.error('Failed to load dashboards:', err)
      }
    }
    loadDashboards()
  }, [connectionId, setDashboards])

  const handleCreate = async () => {
    if (!newName.trim() || !connectionId) return
    try {
      await App.CreateDashboard(newName.trim(), '', connectionId)
      const list = await App.ListDashboards(connectionId)
      const mapped = (list || []).map((d: any) => ({
        id: d.ID,
        name: d.Name,
        description: d.Description,
      }))
      setDashboards(mapped)
      setShowCreateModal(false)
      setNewName('')
    } catch (err) {
      console.error('Failed to create dashboard:', err)
    }
  }

  const handleDelete = async (e: React.MouseEvent, dashboardId: string) => {
    e.stopPropagation()
    try {
      await App.DeleteDashboard(dashboardId)
      removeDashboard(dashboardId)
    } catch (err) {
      console.error('Failed to delete dashboard:', err)
    }
  }

  return (
    <div className="w-64 h-full bg-gray-50 dark:bg-gray-950 border-r border-gray-200 dark:border-gray-800 flex flex-col">
      <div className="p-4 border-b border-gray-200 dark:border-gray-800">
        <div className="flex items-center justify-between mb-3">
          <h2 className="text-lg font-semibold text-gray-800 dark:text-gray-200">Dashboards</h2>
          <button
            onClick={() => setShowCreateModal(true)}
            className="px-3 py-1 bg-blue-600 text-white text-sm rounded hover:bg-blue-700 transition"
          >
            <Plus size={16} />
          </button>
        </div>
      </div>

      <div className="flex-1 overflow-y-auto">
        {dashboards.length === 0 ? (
          <div className="p-4 text-center text-gray-500 text-sm">
            No dashboards yet
          </div>
        ) : (
          dashboards.map((dashboard: any) => (
            <button
              key={dashboard.id}
              onClick={() => onSelectDashboard(dashboard.id)}
              className="w-full px-4 py-3 text-left hover:bg-gray-100 dark:hover:bg-gray-800 transition flex items-center justify-between group"
            >
              <div className="flex items-center gap-2">
                <LayoutDashboard size={16} className="text-gray-400" />
                <div>
                  <div className="text-sm font-medium text-gray-700 dark:text-gray-300">{dashboard.name}</div>
                  {dashboard.description && (
                    <div className="text-xs text-gray-400">{dashboard.description}</div>
                  )}
                </div>
              </div>
              <button
                onClick={(e) => handleDelete(e, dashboard.id)}
                className="p-1 text-gray-400 hover:text-red-600 opacity-0 group-hover:opacity-100 transition"
              >
                <Trash2 size={14} />
              </button>
            </button>
          ))
        )}
      </div>

      {showCreateModal && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
          <div className="bg-white dark:bg-gray-900 rounded-xl p-6 w-80 shadow-xl">
            <h3 className="text-lg font-semibold mb-4 dark:text-gray-200">New Dashboard</h3>
            <input
              type="text"
              placeholder="Dashboard name"
              value={newName}
              onChange={(e) => setNewName(e.target.value)}
              className="w-full px-3 py-2 border border-gray-300 dark:border-gray-700 rounded-lg mb-4 dark:bg-gray-800 dark:text-gray-200"
              onKeyDown={(e) => e.key === 'Enter' && handleCreate()}
              autoFocus
            />
            <div className="flex gap-2 justify-end">
              <button
                onClick={() => setShowCreateModal(false)}
                className="px-4 py-2 text-gray-600 dark:text-gray-400 hover:bg-gray-100 dark:hover:bg-gray-800 rounded-lg"
              >
                Cancel
              </button>
              <button
                onClick={handleCreate}
                className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700"
              >
                Create
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

export default DashboardList
