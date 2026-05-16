import { useDashboardStore } from '../stores/dashboardStore'

export default function DashboardList() {
  const { dashboards, setActiveDashboard } = useDashboardStore()

  return (
    <div className="p-4">
      <h2 className="text-lg font-bold mb-4">Dashboards</h2>
      <div className="space-y-2">
        {dashboards.map((dashboard) => (
          <button
            key={dashboard.id}
            onClick={() => setActiveDashboard(dashboard)}
            className="w-full text-left p-3 rounded border hover:bg-gray-50"
          >
            <div className="font-medium">{dashboard.name}</div>
            {dashboard.description && (
              <div className="text-sm text-gray-500">{dashboard.description}</div>
            )}
          </button>
        ))}
        {dashboards.length === 0 && (
          <div className="text-gray-400 text-center py-8">No dashboards yet</div>
        )}
      </div>
    </div>
  )
}
