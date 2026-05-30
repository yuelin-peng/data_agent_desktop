import React, { useState } from 'react'
import { ChartRenderer } from './ChartRenderer'
import { ChartConfigPanel } from './ChartConfigPanel'
import { Settings, X } from 'lucide-react'

interface DashboardCanvasProps {
  charts: Array<any>
  onChartTypeChange: (chartId: string, newType: string) => void
}

export const DashboardCanvas: React.FC<DashboardCanvasProps> = ({
  charts,
  onChartTypeChange,
}) => {
  const [configChartId, setConfigChartId] = useState<string | null>(null)

  const selectedChart = charts.find((c: any) => c.id === configChartId)

  return (
    <div className="flex h-full">
      <div className="flex-1 p-4">
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {charts.map((chart: any) => (
            <div
              key={chart.id}
              className="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 shadow-sm overflow-hidden"
            >
              <div className="flex items-center justify-between px-4 py-2 border-b border-gray-100 dark:border-gray-800">
                <span className="text-sm font-medium text-gray-700 dark:text-gray-300">{chart.title}</span>
                <button
                  onClick={() => setConfigChartId(chart.id)}
                  className="p-1 text-gray-400 hover:text-blue-600 hover:bg-blue-50 dark:hover:bg-blue-900/20 rounded transition"
                >
                  <Settings size={14} />
                </button>
              </div>
              <div className="h-64 p-4">
                <ChartRenderer
                  chartType={chart.chartType}
                  data={[]}
                  title={chart.title}
                />
              </div>
            </div>
          ))}
        </div>
      </div>

      {selectedChart && (
        <div className="w-80 border-l border-gray-200 dark:border-gray-800 bg-gray-50 dark:bg-gray-950 p-4">
          <div className="flex items-center justify-between mb-4">
            <h3 className="text-sm font-semibold text-gray-700 dark:text-gray-300">Configure Chart</h3>
            <button
              onClick={() => setConfigChartId(null)}
              className="p-1 text-gray-400 hover:text-gray-600 dark:hover:text-gray-300"
            >
              <X size={16} />
            </button>
          </div>
          <ChartConfigPanel
            chartId={selectedChart.id}
            currentType={selectedChart.chartType}
            onTypeChange={(id, type) => {
              onChartTypeChange(id, type)
              setConfigChartId(null)
            }}
          />
        </div>
      )}
    </div>
  )
}

export default DashboardCanvas
