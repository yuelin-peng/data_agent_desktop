import { useState, useEffect } from 'react'
import { useDashboardStore } from '../stores/dashboardStore'
import * as App from '../lib/bindings'

export default function DashboardListPage() {
  const { dashboards, setDashboards, setActiveDashboard, activeDashboard } = useDashboardStore()
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    const loadAll = async () => {
      setLoading(true)
      try {
        // Get all connections, then load dashboards for each
        const connections = await App.ConnectionList()
        const all: Array<{ id: string; name: string; description?: string }> = []
        for (const conn of connections || []) {
          try {
            const list = await App.ListDashboards(conn.id)
            const mapped = (list || []).map((d: any) => ({
              id: d.ID,
              name: d.Name,
              description: d.Description,
            }))
            all.push(...mapped)
          } catch {
            // Ignore per-connection errors
          }
        }
        setDashboards(all)
      } catch (err) {
        console.error('Failed to load dashboards:', err)
      } finally {
        setLoading(false)
      }
    }
    loadAll()
  }, [setDashboards])

  return (
    <div className="p-4 h-full flex flex-col">
      <h2 className="text-lg font-bold mb-4 text-gray-900 dark:text-gray-100">Dashboards</h2>
      {loading && (
        <div className="text-sm text-gray-500 mb-2">Loading...</div>
      )}
      <div className="space-y-2 flex-1 overflow-y-auto">
        {dashboards.map((dashboard) => (
          <button
            key={dashboard.id}
            onClick={() => setActiveDashboard(dashboard)}
            className={`w-full text-left p-3 rounded-lg border transition-colors ${
              activeDashboard?.id === dashboard.id
                ? 'border-blue-500 bg-blue-50 dark:bg-blue-900/20'
                : 'border-gray-200 dark:border-gray-700 hover:bg-gray-50 dark:hover:bg-gray-800 bg-white dark:bg-gray-900'
            }`}
          >
            <div className="font-medium text-gray-900 dark:text-gray-100">{dashboard.name}</div>
            {dashboard.description && (
              <div className="text-sm text-gray-500 dark:text-gray-400">{dashboard.description}</div>
            )}
          </button>
        ))}
        {dashboards.length === 0 && !loading && (
          <div className="text-gray-400 dark:text-gray-500 text-center py-8">
            No dashboards yet. Pin SQL from chat to create one.
          </div>
        )}
      </div>
    </div>
  )
}
