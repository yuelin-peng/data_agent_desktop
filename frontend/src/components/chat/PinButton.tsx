import React, { useState, useEffect } from 'react'
import { Pin, Check, Loader2, Plus } from 'lucide-react'
import * as App from '../../lib/bindings'

interface PinButtonProps {
  messageId: string
  sqlQuery: string
  connectionId: string
}

export const PinButton: React.FC<PinButtonProps> = ({ messageId, sqlQuery, connectionId }) => {
  const [showModal, setShowModal] = useState(false)
  const [dashboards, setDashboards] = useState<Array<{id: string; name: string}>>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [selectedDashboard, setSelectedDashboard] = useState('')
  const [chartTitle, setChartTitle] = useState('')
  const [chartType, setChartType] = useState('bar')
  const [isPinned, setIsPinned] = useState(false)
  const [pinning, setPinning] = useState(false)
  const [showCreateInput, setShowCreateInput] = useState(false)
  const [newDashboardName, setNewDashboardName] = useState('')

  // Load dashboards whenever modal opens
  useEffect(() => {
    if (!showModal) return
    
    let cancelled = false
    setLoading(true)
    setError(null)
    
    const load = async () => {
      try {
        const list = await App.ListDashboards(connectionId)
        if (!cancelled) {
          // Bindings return PascalCase fields (ID, Name) from Go structs
          const mapped = (list || []).map((d: any) => ({ id: d.ID, name: d.Name }))
          setDashboards(mapped)
        }
      } catch (err: any) {
        if (!cancelled) {
          setError(err?.message || 'Failed to load dashboards')
          setDashboards([])
        }
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    
    load()
    return () => { cancelled = true }
  }, [showModal, connectionId])

  const handleOpenModal = () => {
    setShowModal(true)
    setSelectedDashboard('')
    setChartTitle('')
    setError(null)
  }

  const handlePin = async () => {
    if (!selectedDashboard || !chartTitle) return
    setPinning(true)
    try {
      await App.PinSQLToDashboard(selectedDashboard, messageId, chartTitle, chartType, sqlQuery, {})
      setIsPinned(true)
      setShowModal(false)
    } catch (err: any) {
      setError(err?.message || 'Failed to pin chart')
    } finally {
      setPinning(false)
    }
  }

  const handleCreateDashboard = async () => {
    if (!newDashboardName.trim()) {
      setShowCreateInput(false)
      return
    }
    setLoading(true)
    setError(null)
    try {
      const dashboard = await App.CreateDashboard(newDashboardName.trim(), '', connectionId)
      if (!dashboard) {
        setError('Dashboard creation returned empty')
        return
      }
      // Bindings use PascalCase (ID, Name) matching Go struct fields
      const newDashboard = { id: dashboard.ID, name: dashboard.Name }
      setDashboards(prev => [...prev, newDashboard])
      setSelectedDashboard(dashboard.ID)
      setShowCreateInput(false)
      setNewDashboardName('')
    } catch (err: any) {
      setError(err?.message || 'Failed to create dashboard')
    } finally {
      setLoading(false)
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
        className="flex items-center gap-1 px-2 py-1 text-xs text-gray-500 hover:text-blue-600 hover:bg-blue-50 dark:hover:bg-blue-900/20 rounded transition"
        title="Pin to dashboard"
      >
        <Pin size={12} />
        Pin
      </button>

      {showModal && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
          <div className="bg-white dark:bg-gray-900 rounded-xl p-6 w-[28rem] shadow-xl max-h-[90vh] overflow-y-auto">
            <h3 className="text-lg font-semibold mb-4 dark:text-gray-200">Pin to Dashboard</h3>

            {error && (
              <div className="mb-4 p-3 bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-900/30 rounded-lg text-sm text-red-700 dark:text-red-400">
                {error}
              </div>
            )}

            <div className="space-y-3">
              <div>
                <div className="flex items-center justify-between mb-1">
                  <label className="text-sm text-gray-600 dark:text-gray-400">Dashboard</label>
                  {!showCreateInput && (
                    <button
                      onClick={() => { setShowCreateInput(true); setNewDashboardName('') }}
                      disabled={loading}
                      className="flex items-center gap-1 text-xs text-blue-600 hover:text-blue-700 disabled:opacity-50"
                    >
                      <Plus size={12} />
                      New
                    </button>
                  )}
                </div>

                {showCreateInput && (
                  <div className="flex gap-2 mb-2">
                    <input
                      type="text"
                      value={newDashboardName}
                      onChange={(e) => setNewDashboardName(e.target.value)}
                      placeholder="Dashboard name"
                      className="flex-1 px-3 py-2 border border-gray-300 dark:border-gray-700 rounded-lg dark:bg-gray-800 dark:text-gray-200 text-sm"
                      autoFocus
                      onKeyDown={(e) => {
                        if (e.key === 'Enter') handleCreateDashboard()
                        if (e.key === 'Escape') setShowCreateInput(false)
                      }}
                    />
                    <button
                      onClick={handleCreateDashboard}
                      disabled={loading || !newDashboardName.trim()}
                      className="px-3 py-2 bg-blue-600 text-white text-sm rounded-lg hover:bg-blue-700 disabled:opacity-50"
                    >
                      {loading ? <Loader2 size={14} className="animate-spin" /> : 'Create'}
                    </button>
                    <button
                      onClick={() => setShowCreateInput(false)}
                      className="px-3 py-2 text-gray-600 dark:text-gray-400 text-sm hover:bg-gray-100 dark:hover:bg-gray-800 rounded-lg"
                    >
                      Cancel
                    </button>
                  </div>
                )}

                {loading && !showCreateInput ? (
                  <div className="flex items-center gap-2 py-2 text-sm text-gray-500">
                    <Loader2 size={14} className="animate-spin" />
                    Loading dashboards...
                  </div>
                ) : (
                  <select
                    value={selectedDashboard}
                    onChange={(e) => setSelectedDashboard(e.target.value)}
                    className="w-full px-3 py-2 border border-gray-300 dark:border-gray-700 rounded-lg dark:bg-gray-800 dark:text-gray-200"
                  >
                    <option value="">{dashboards.length === 0 ? 'No dashboards — create one above' : 'Select dashboard...'}</option>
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
                disabled={!selectedDashboard || !chartTitle || pinning}
                className="flex items-center gap-2 px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                {pinning && <Loader2 size={14} className="animate-spin" />}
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
