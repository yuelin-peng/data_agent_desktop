import { useDashboardStore } from '../stores/dashboardStore'

export default function DashboardCanvas() {
  const { activeDashboard } = useDashboardStore()

  if (!activeDashboard) {
    return (
      <div className="flex items-center justify-center h-96 text-gray-400">
        Select or create a dashboard to get started
      </div>
    )
  }

  return (
    <div className="p-4">
      <h2 className="text-xl font-bold mb-4">{activeDashboard.name}</h2>
      <div className="bg-gray-50 border-2 border-dashed border-gray-300 rounded-lg h-96 flex items-center justify-center">
        <span className="text-gray-400">Drag widgets here</span>
      </div>
    </div>
  )
}
