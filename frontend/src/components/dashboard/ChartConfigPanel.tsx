import React, { useState } from 'react'

interface ChartConfigPanelProps {
  chartId: string
  currentType: string
  onTypeChange: (chartId: string, newType: string) => void
}

const CHART_TYPES = [
  { value: 'bar', label: 'Bar Chart' },
  { value: 'line', label: 'Line Chart' },
  { value: 'area', label: 'Area Chart' },
  { value: 'pie', label: 'Pie Chart' },
  { value: 'scatter', label: 'Scatter Plot' },
  { value: 'table', label: 'Data Table' },
  { value: 'metric', label: 'Metric Card' },
]

export const ChartConfigPanel: React.FC<ChartConfigPanelProps> = ({
  chartId,
  currentType,
  onTypeChange,
}) => {
  const [selectedType, setSelectedType] = useState(currentType)

  const handleChange = (type: string) => {
    setSelectedType(type)
    onTypeChange(chartId, type)
  }

  return (
    <div className="p-4 bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 shadow-sm">
      <h3 className="text-sm font-semibold text-gray-700 dark:text-gray-300 mb-3">Chart Configuration</h3>
      
      <div className="space-y-2">
        <label className="block text-xs text-gray-500 dark:text-gray-400">Chart Type</label>
        <div className="grid grid-cols-2 gap-2">
          {CHART_TYPES.map((type) => (
            <button
              key={type.value}
              onClick={() => handleChange(type.value)}
              className={`px-3 py-2 text-xs rounded-lg border transition ${
                selectedType === type.value
                  ? 'bg-blue-50 dark:bg-blue-900/20 border-blue-300 dark:border-blue-700 text-blue-700 dark:text-blue-400'
                  : 'bg-white dark:bg-gray-800 border-gray-200 dark:border-gray-700 text-gray-600 dark:text-gray-400 hover:bg-gray-50 dark:hover:bg-gray-700'
              }`}
            >
              {type.label}
            </button>
          ))}
        </div>
      </div>
    </div>
  )
}

export default ChartConfigPanel
