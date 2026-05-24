import { useDashboardStore } from '../stores/dashboardStore'

export default function DashboardList() {
  const { dashboards, setActiveDashboard } = useDashboardStore()

  return (
    <div className="p-4">
      <h2 className="text-lg font-bold mb-4 text-gray-900 dark:text-gray-100">Dashboards</h2>
      <div className="space-y-2">
        {dashboards.map((dashboard) => (
          <button
            key={dashboard.id}
            onClick={() => setActiveDashboard(dashboard)}
            className="w-full text-left p-3 rounded-lg border border-gray-200 dark:border-gray-700 hover:bg-gray-50 dark:hover:bg-gray-800 bg-white dark:bg-gray-900 transition-colors"
          >
            <div className="font-medium text-gray-900 dark:text-gray-100">{dashboard.name}</div>
            {dashboard.description && (
              <div className="text-sm text-gray-500 dark:text-gray-400">{dashboard.description}</div>
            )}
          </button>
        ))}
        {dashboards.length === 0 && (
          <div className="text-gray-400 dark:text-gray-500 text-center py-8">No dashboards yet</div>
        )}
      </div>
    </div>
  )
}
