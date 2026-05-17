import React, { useEffect } from 'react'
import { Sidebar } from './components/sidebar/Sidebar'
import { TitleBar } from './components/TitleBar'
import { useAppStore } from './stores/appStore'

const ChatPage = React.lazy(() => import('./pages/ChatPage'))
const DashboardPage = React.lazy(() => import('./pages/DashboardPage'))
const SettingsPage = React.lazy(() => import('./pages/SettingsPage'))
const McpConfigPage = React.lazy(() => import('./pages/McpConfigPage'))

export const App: React.FC = () => {
  const { activeWorkspace } = useAppStore()

  useEffect(() => {
    const unsubscribeChat = window.electron.events.onNewChat(() => {
      useAppStore.getState().setActiveWorkspace('chat')
    })

    const unsubscribeDashboard = window.electron.events.onNewDashboard(() => {
      useAppStore.getState().setActiveWorkspace('dashboard')
    })

    return () => {
      unsubscribeChat()
      unsubscribeDashboard()
    }
  }, [])

  const renderWorkspace = () => {
    switch (activeWorkspace) {
      case 'chat':
        return <ChatPage />
      case 'dashboard':
        return <DashboardPage />
      case 'settings':
        return <SettingsPage />
      case 'mcp':
        return <McpConfigPage />
      default:
        return <ChatPage />
    }
  }

  return (
    <div className="flex h-screen flex-col bg-surface-secondary">
      <a
        href="#main-content"
        className="sr-only absolute left-0 top-0 z-50 bg-primary-600 px-4 py-2 text-white focus:not-sr-only focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2"
      >
        Skip to main content
      </a>
      <TitleBar />
      <div className="flex flex-1 overflow-hidden">
        <Sidebar />
        <main
          id="main-content"
          className="flex-1 overflow-auto bg-surface-secondary"
          role="main"
        >
          <React.Suspense
            fallback={
              <div className="flex h-full items-center justify-center">
                <div className="h-8 w-8 animate-spin rounded-full border-2 border-primary-500 border-t-transparent" />
              </div>
            }
          >
            {renderWorkspace()}
          </React.Suspense>
        </main>
      </div>
    </div>
  )
}

export default App
