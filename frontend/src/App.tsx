import { useState } from 'react'
import { ThemeProvider } from './contexts/ThemeContext'
import TitleBar from './components/TitleBar'
import Sidebar from './components/Sidebar'
// ConnectionSettings is now rendered inside SettingsPanel
import DashboardCanvas from './pages/DashboardCanvas'
import DashboardList from './pages/DashboardList'
import ChatPage from './pages/ChatPage'
import { SettingsPanel } from './components/settings/SettingsPanel'
import { WailsRuntimeWarning } from './components/WailsRuntimeWarning'

function App() {
  const [activeTab, setActiveTab] = useState('chat')

  return (
    <ThemeProvider>
      <div className="h-screen flex flex-col bg-gray-50 dark:bg-gray-950 overflow-hidden">
        <WailsRuntimeWarning />
        {/* Native desktop title bar */}
        <TitleBar title="DataAgent Desktop" />

        {/* Main layout */}
        <div className="flex-1 flex overflow-hidden">
          {/* Sidebar Navigation */}
          <Sidebar activeTab={activeTab} onTabChange={setActiveTab} />

          {/* Content Area */}
          <main className="flex-1 overflow-auto bg-gray-50 dark:bg-gray-950">
            {activeTab === 'chat' && <ChatPage />}
            {activeTab === 'dashboards' && (
              <div className="h-full p-6">
                <div className="grid grid-cols-4 gap-6 h-full">
                  <div className="col-span-1">
                    <DashboardList />
                  </div>
                  <div className="col-span-3">
                    <DashboardCanvas />
                  </div>
                </div>
              </div>
            )}
            {activeTab === 'settings' && (
              <div className="p-6 h-full overflow-auto">
                <SettingsPanel />
              </div>
            )}
          </main>
        </div>
      </div>
    </ThemeProvider>
  )
}

export default App
