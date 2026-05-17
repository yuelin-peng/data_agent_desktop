import { useState } from 'react'
import TitleBar from './components/TitleBar'
import QueryInput from './components/QueryInput'
import ResultsTable from './components/ResultsTable'
import ChartRenderer from './components/ChartRenderer'
import VisualizationSelector from './components/VisualizationSelector'
import ExportDialog from './components/ExportDialog'
import QueryProgress from './components/QueryProgress'
import PiiMaskIndicator from './components/PiiMaskIndicator'
import ConnectionSettings from './pages/ConnectionSettings'
import DashboardCanvas from './pages/DashboardCanvas'
import DashboardList from './pages/DashboardList'
import MetricBuilder from './pages/MetricBuilder'
import AliasManager from './pages/AliasManager'
import DocumentUpload from './components/DocumentUpload'
import QueryHistory from './pages/QueryHistory'
import LlmSettings from './pages/LlmSettings'

function App() {
  const [activeTab, setActiveTab] = useState('query')

  return (
    <div className="h-screen flex flex-col bg-gray-50 overflow-hidden">
      {/* Native desktop title bar */}
      <TitleBar title="DataAgent Desktop" />

      {/* App header */}
      <header className="bg-white border-b border-gray-200">
        <div className="px-6 py-3">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-3">
              <div className="w-8 h-8 rounded-lg bg-blue-600 flex items-center justify-center">
                <svg className="w-5 h-5 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 7v10c0 2.21 3.582 4 8 4s8-1.79 8-4V7M4 7c0 2.21 3.582 4 8 4s8-1.79 8-4M4 7c0-2.21 3.582-4 8-4s8 1.79 8 4" />
                </svg>
              </div>
              <div>
                <h1 className="text-lg font-bold text-gray-900 leading-tight">DataAgent Desktop</h1>
                <p className="text-xs text-gray-500">Natural Language to SQL Query Engine</p>
              </div>
            </div>
            <div className="flex items-center gap-3">
              <span className="text-xs text-gray-400 bg-gray-100 px-2 py-1 rounded">Desktop App</span>
              <PiiMaskIndicator />
            </div>
          </div>

          {/* Tab navigation */}
          <nav className="flex gap-1 mt-3">
            {[
              { id: 'query', label: 'Query', icon: 'M8 9l3 3-3 3m5 0h3' },
              { id: 'history', label: 'History', icon: 'M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z' },
              { id: 'dashboards', label: 'Dashboards', icon: 'M4 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2V6zM14 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2V6zM4 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2v-2zM14 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2v-2z' },
              { id: 'metrics', label: 'Metrics', icon: 'M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z' },
              { id: 'aliases', label: 'Aliases', icon: 'M7 7h.01M7 3h5c.512 0 1.024.195 1.414.586l7 7a2 2 0 010 2.828l-7 7a2 2 0 01-2.828 0l-7-7A1.994 1.994 0 013 12V7a4 4 0 014-4z' },
              { id: 'documents', label: 'Documents', icon: 'M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z' },
              { id: 'llm', label: 'LLM', icon: 'M9.75 17L9 20l-1 1h8l-1-1-.75-3M3 13h18M5 17h14a2 2 0 002-2V5a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z' },
              { id: 'settings', label: 'Settings', icon: 'M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z M15 12a3 3 0 11-6 0 3 3 0 016 0z' },
            ].map((tab) => (
              <button
                key={tab.id}
                onClick={() => setActiveTab(tab.id)}
                className={`flex items-center gap-2 px-4 py-2 text-sm font-medium rounded-t-lg transition-colors ${
                  activeTab === tab.id
                    ? 'bg-blue-600 text-white'
                    : 'text-gray-600 hover:bg-gray-100 hover:text-gray-900'
                }`}
              >
                <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d={tab.icon} />
                </svg>
                {tab.label}
              </button>
            ))}
          </nav>
        </div>
      </header>

      {/* Main content */}
      <main className="flex-1 overflow-auto">
        <div className="p-6">
          {activeTab === 'query' && (
            <div className="space-y-6">
              <QueryInput />
              <VisualizationSelector />
              <div className="grid grid-cols-2 gap-6">
                <ResultsTable />
                <ChartRenderer />
              </div>
              <ExportDialog />
            </div>
          )}
          {activeTab === 'history' && <QueryHistory />}
          {activeTab === 'dashboards' && (
            <div className="grid grid-cols-4 gap-6">
              <div className="col-span-1">
                <DashboardList />
              </div>
              <div className="col-span-3">
                <DashboardCanvas />
              </div>
            </div>
          )}
          {activeTab === 'metrics' && <MetricBuilder />}
          {activeTab === 'aliases' && <AliasManager />}
          {activeTab === 'documents' && <DocumentUpload />}
          {activeTab === 'llm' && <LlmSettings />}
          {activeTab === 'settings' && <ConnectionSettings />}
        </div>
      </main>

      <QueryProgress />
    </div>
  )
}

export default App
