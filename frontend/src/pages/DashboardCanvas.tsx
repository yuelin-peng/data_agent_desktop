import { useDashboardStore } from '../stores/dashboardStore'

export default function DashboardCanvas() {
  const { activeDashboard } = useDashboardStore()

  if (!activeDashboard) {
    return (
      <div className="flex items-center justify-center h-96 text-gray-400 dark:text-gray-500">
        Select or create a dashboard to get started
      </div>
    )
  }

  return (
    <div className="p-4">
      <h2 className="text-xl font-bold mb-4 text-gray-900 dark:text-gray-100">{activeDashboard.name}</h2>
      <div className="bg-gray-50 dark:bg-gray-800/50 border-2 border-dashed border-gray-300 dark:border-gray-700 rounded-lg h-96 flex items-center justify-center">
        <span className="text-gray-400 dark:text-gray-500">Drag widgets here</span>
      </div>
    </div>
  )
}
