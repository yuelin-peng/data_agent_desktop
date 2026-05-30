import React, { useState } from 'react'
import { ThemeSettings } from './ThemeSettings'
import { LLMSettings } from './LLMSettings'
import { SystemSettings } from './SystemSettings'
import { DBProviderSelector } from './DBProviderSelector'
import ConnectionSettings from '../../pages/ConnectionSettings'
import { useSettingsBindings } from '../../hooks/useSettingsBindings'

const ProviderSettings: React.FC = () => (
  <div className="space-y-8">
    <DBProviderSelector />
    <div className="border-t border-gray-200 pt-6">
      <LLMSettings />
    </div>
  </div>
)

export const SettingsPanel: React.FC = () => {
  const [activeTab, setActiveTab] = useState<'theme' | 'providers' | 'llm' | 'system' | 'connections'>('theme')
  const [showExportWarning, setShowExportWarning] = useState(false)
  const [isExporting, setIsExporting] = useState(false)
  const [exportResult, setExportResult] = useState<{ success: boolean; message: string } | null>(null)

  // Load settings from backend on mount
  useSettingsBindings()

  const tabs = [
    { id: 'theme' as const, label: 'Theme', component: ThemeSettings },
    { id: 'providers' as const, label: 'Providers', component: ProviderSettings },
    { id: 'llm' as const, label: 'LLM', component: LLMSettings },
    { id: 'system' as const, label: 'System', component: SystemSettings },
    { id: 'connections' as const, label: 'Connections', component: ConnectionSettings },
  ]

  const ActiveComponent = tabs.find((t) => t.id === activeTab)?.component || ThemeSettings

  const handleExport = () => {
    setShowExportWarning(true)
  }

  const confirmExport = async () => {
    setShowExportWarning(false)
    setIsExporting(true)
    setExportResult(null)

    try {
      // @ts-ignore - Wails runtime binding
      if (window.go?.app?.App?.ExportData) {
        // @ts-ignore
        const result = await window.go.app.App.ExportData('')
        setExportResult({
          success: true,
          message: `Export successful! ${result.session_count} sessions, ${result.message_count} messages exported to ${result.file_path}`
        })
      } else {
        setExportResult({
          success: false,
          message: 'Export function not available in this build'
        })
      }
    } catch (err: any) {
      setExportResult({
        success: false,
        message: `Export failed: ${err.message || 'Unknown error'}`
      })
    } finally {
      setIsExporting(false)
    }
  }

  return (
    <div className="w-full max-w-2xl mx-auto bg-white rounded-lg shadow">
      <div className="border-b border-gray-200">
        <div className="flex">
          {tabs.map((tab) => (
            <button
              key={tab.id}
              onClick={() => setActiveTab(tab.id)}
              className={`px-6 py-3 text-sm font-medium border-b-2 transition ${
                activeTab === tab.id
                  ? 'border-blue-500 text-blue-600'
                  : 'border-transparent text-gray-500 hover:text-gray-700'
              }`}
            >
              {tab.label}
            </button>
          ))}
        </div>
      </div>

      <div className="p-6">
        <ActiveComponent />
      </div>

      {/* Export/Import Section */}
      <div className="border-t border-gray-200 p-6">
        <h4 className="text-sm font-semibold text-gray-700 mb-3">Data Management</h4>
        <div className="flex gap-3">
          <button
            onClick={handleExport}
            className="px-4 py-2 bg-gray-100 text-gray-700 text-sm rounded hover:bg-gray-200 transition"
          >
            Export Data
          </button>
          <button
            onClick={() => console.log('Import clicked')}
            className="px-4 py-2 bg-gray-100 text-gray-700 text-sm rounded hover:bg-gray-200 transition"
          >
            Import Data
          </button>
        </div>

        {isExporting && (
          <div className="mt-4 p-4 bg-blue-50 border border-blue-200 rounded">
            <p className="text-sm text-blue-700">Exporting data, please wait...</p>
          </div>
        )}

        {exportResult && (
          <div className={`mt-4 p-4 rounded border ${exportResult.success ? 'bg-green-50 border-green-200' : 'bg-red-50 border-red-200'}`}>
            <p className={`text-sm font-medium ${exportResult.success ? 'text-green-800' : 'text-red-800'}`}>
              {exportResult.success ? 'Export Complete' : 'Export Failed'}
            </p>
            <p className={`text-sm mt-1 ${exportResult.success ? 'text-green-700' : 'text-red-700'}`}>
              {exportResult.message}
            </p>
            <button
              onClick={() => setExportResult(null)}
              className="mt-2 text-xs text-gray-500 hover:text-gray-700 underline"
            >
              Dismiss
            </button>
          </div>
        )}

        {showExportWarning && (
          <div className="mt-4 p-4 bg-yellow-50 border border-yellow-200 rounded">
            <p className="text-sm text-yellow-800 font-medium mb-2">
              Warning: Sensitive Data Export
            </p>
            <p className="text-sm text-yellow-700 mb-3">
              The exported file may contain sensitive business data including chat messages,
              database connection details, and configuration settings. Please store the export
              file securely.
            </p>
            <div className="flex gap-2">
              <button
                onClick={confirmExport}
                disabled={isExporting}
                className="px-3 py-1 bg-yellow-600 text-white text-sm rounded hover:bg-yellow-700 disabled:opacity-50"
              >
                I Understand, Export
              </button>
              <button
                onClick={() => setShowExportWarning(false)}
                disabled={isExporting}
                className="px-3 py-1 bg-gray-200 text-gray-700 text-sm rounded hover:bg-gray-300 disabled:opacity-50"
              >
                Cancel
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}
