import React, { useState } from 'react'
import { ThemeSettings } from './ThemeSettings'
import { LLMSettings } from './LLMSettings'
import { SystemSettings } from './SystemSettings'

export const SettingsPanel: React.FC = () => {
  const [activeTab, setActiveTab] = useState<'theme' | 'llm' | 'system'>('theme')
  const [showExportWarning, setShowExportWarning] = useState(false)

  const tabs = [
    { id: 'theme' as const, label: 'Theme', component: ThemeSettings },
    { id: 'llm' as const, label: 'LLM', component: LLMSettings },
    { id: 'system' as const, label: 'System', component: SystemSettings },
  ]

  const ActiveComponent = tabs.find((t) => t.id === activeTab)?.component || ThemeSettings

  const handleExport = () => {
    setShowExportWarning(true)
  }

  const confirmExport = () => {
    setShowExportWarning(false)
    // TODO: Call Wails ExportData binding
    console.log('Export confirmed')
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
                className="px-3 py-1 bg-yellow-600 text-white text-sm rounded hover:bg-yellow-700"
              >
                I Understand, Export
              </button>
              <button
                onClick={() => setShowExportWarning(false)}
                className="px-3 py-1 bg-gray-200 text-gray-700 text-sm rounded hover:bg-gray-300"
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
