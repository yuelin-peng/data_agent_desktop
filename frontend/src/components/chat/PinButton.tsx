import React, { useState } from 'react'
import { Pin, Check } from 'lucide-react'

interface PinButtonProps {
  messageId: string
  sqlQuery: string
  connectionId: string
}

/** Get the Wails runtime app object (injected at runtime, not from static bindings) */
function getApp(): any {
  return (window as any).go?.app?.App
}

export const PinButton: React.FC<PinButtonProps> = ({ messageId, sqlQuery, connectionId }) => {
  const [isPinning, setIsPinning] = useState(false)
  const [showModal, setShowModal] = useState(false)
  const [dashboards, setDashboards] = useState<Array<{id: string; name: string}>>([])
  const [selectedDashboard, setSelectedDashboard] = useState('')
  const [chartTitle, setChartTitle] = useState('')
  const [chartType, setChartType] = useState('bar')
  const [isPinned, setIsPinned] = useState(false)

  const handleOpenModal = async () => {
    setIsPinning(true)
    try {
      const app = getApp()
      if (!app?.ListDashboards) {
        console.error('Wails runtime not ready: ListDashboards not available')
        return
      }
      const list = await app.ListDashboards(connectionId)
      setDashboards(list || [])
      setShowModal(true)
    } catch (err) {
      console.error('Failed to load dashboards:', err)
    } finally {
      setIsPinning(false)
    }
  }

  const handlePin = async () => {
    if (!selectedDashboard || !chartTitle) return
    try {
      const app = getApp()
      if (!app?.PinSQLToDashboard) {
        console.error('Wails runtime not ready: PinSQLToDashboard not available')
        return
      }
      await app.PinSQLToDashboard(selectedDashboard, messageId, chartTitle, chartType, sqlQuery, {})
      setIsPinned(true)
      setShowModal(false)
    } catch (err) {
      console.error('Failed to pin chart:', err)
    }
  }

  if (isPinned) {
    return (
      <button className="flex items-center gap-1 px-2 py-1 text-xs text-green-600 bg-green-50 dark:bg-green-900/20 rounded">
        <Check size={12} />
        Pinned
      </button>
    )
  }

  return (
    <>
      <button
        onClick={handleOpenModal}
        disabled={isPinning}
        className="flex items-center gap-1 px-2 py-1 text-xs text-gray-500 hover:text-blue-600 hover:bg-blue-50 dark:hover:bg-blue-900/20 rounded transition"
        title="Pin to dashboard"
      >
        <Pin size={12} />
        {isPinning ? 'Loading...' : 'Pin'}
      </button>

      {showModal && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
          <div className="bg-white dark:bg-gray-900 rounded-xl p-6 w-96 shadow-xl">
            <h3 className="text-lg font-semibold mb-4 dark:text-gray-200">Pin to Dashboard</h3>

            <div className="space-y-3">
              <div>
                <label className="block text-sm text-gray-600 dark:text-gray-400 mb-1">Dashboard</label>
                {dashboards.length === 0 ? (
                  <p className="text-sm text-gray-500 dark:text-gray-500">No dashboards available. Create one first.</p>
                ) : (
                  <select
                    value={selectedDashboard}
                    onChange={(e) => setSelectedDashboard(e.target.value)}
                    className="w-full px-3 py-2 border border-gray-300 dark:border-gray-700 rounded-lg dark:bg-gray-800 dark:text-gray-200"
                  >
                    <option value="">Select dashboard...</option>
                    {dashboards.map((d) => (
                      <option key={d.id} value={d.id}>{d.name}</option>
                    ))}
                  </select>
                )}
              </div>

              <div>
                <label className="block text-sm text-gray-600 dark:text-gray-400 mb-1">Chart Title</label>
                <input
                  type="text"
                  value={chartTitle}
                  onChange={(e) => setChartTitle(e.target.value)}
                  placeholder="Enter chart title"
                  className="w-full px-3 py-2 border border-gray-300 dark:border-gray-700 rounded-lg dark:bg-gray-800 dark:text-gray-200"
                />
              </div>

              <div>
                <label className="block text-sm text-gray-600 dark:text-gray-400 mb-1">Chart Type</label>
                <select
                  value={chartType}
                  onChange={(e) => setChartType(e.target.value)}
                  className="w-full px-3 py-2 border border-gray-300 dark:border-gray-700 rounded-lg dark:bg-gray-800 dark:text-gray-200"
                >
                  <option value="bar">Bar</option>
                  <option value="line">Line</option>
                  <option value="area">Area</option>
                  <option value="pie">Pie</option>
                  <option value="table">Table</option>
                  <option value="metric">Metric</option>
                  <option value="scatter">Scatter</option>
                </select>
              </div>
            </div>

            <div className="flex gap-2 justify-end mt-6">
              <button
                onClick={() => setShowModal(false)}
                className="px-4 py-2 text-gray-600 dark:text-gray-400 hover:bg-gray-100 dark:hover:bg-gray-800 rounded-lg"
              >
                Cancel
              </button>
              <button
                onClick={handlePin}
                disabled={!selectedDashboard || !chartTitle}
                className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                Pin Chart
              </button>
            </div>
          </div>
        </div>
      )}
    </>
  )
}

export default PinButton
