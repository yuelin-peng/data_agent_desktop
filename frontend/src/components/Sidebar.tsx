import React, { useState, useEffect } from 'react'
import { MessageSquare, LayoutDashboard, Settings, ChevronLeft, ChevronRight, Bot, Sun, Moon } from 'lucide-react'
import { useTheme } from '../contexts/ThemeContext'
import { ModelSelector } from './chat/ModelSelector'

interface NavItem {
  id: string
  label: string
  icon: React.ReactNode
}

interface SidebarProps {
  activeTab: string
  onTabChange: (tab: string) => void
}

const navItems: NavItem[] = [
  { id: 'chat', label: 'Chat', icon: <MessageSquare size={20} /> },
  { id: 'dashboards', label: 'Dashboards', icon: <LayoutDashboard size={20} /> },
  { id: 'settings', label: 'Settings', icon: <Settings size={20} /> },
]

export const Sidebar: React.FC<SidebarProps> = ({ activeTab, onTabChange }) => {
  const [collapsed, setCollapsed] = useState(false)
  const [autoCollapsed, setAutoCollapsed] = useState(false)
  const { theme, resolvedTheme, toggleTheme } = useTheme()

  // Auto-collapse on narrow windows
  useEffect(() => {
    const checkWidth = () => {
      const narrow = window.innerWidth < 768
      setAutoCollapsed(narrow)
      if (narrow) setCollapsed(true)
    }
    checkWidth()
    window.addEventListener('resize', checkWidth)
    return () => window.removeEventListener('resize', checkWidth)
  }, [])

  const isCollapsed = collapsed || autoCollapsed

  const themeIcon = resolvedTheme === 'dark' ? <Moon size={16} /> : <Sun size={16} />
  const themeLabel = theme === 'system' ? 'Auto' : theme === 'dark' ? 'Dark' : 'Light'

  return (
    <aside
      className={`flex flex-col h-full bg-white dark:bg-gray-900 border-r border-gray-200 dark:border-gray-800 transition-all duration-200 ease-in-out ${
        isCollapsed ? 'w-16' : 'w-56'
      }`}
    >
      {/* App Brand */}
      <div className="flex items-center gap-3 px-4 py-4 border-b border-gray-200 dark:border-gray-800">
        <div className="w-8 h-8 rounded-lg bg-blue-600 flex items-center justify-center shrink-0">
          <Bot size={18} className="text-white" />
        </div>
        {!isCollapsed && (
          <div className="overflow-hidden">
            <h1 className="text-sm font-bold text-gray-900 dark:text-gray-100 leading-tight truncate">
              DataAgent
            </h1>
            <p className="text-[10px] text-gray-500 dark:text-gray-400 truncate">Desktop</p>
          </div>
        )}
      </div>

      {/* Navigation */}
      <nav className="flex-1 px-2 py-3 space-y-1">
        {navItems.map(item => (
          <button
            key={item.id}
            onClick={() => onTabChange(item.id)}
            className={`w-full flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition-all duration-150 ${
              activeTab === item.id
                ? 'bg-blue-50 dark:bg-blue-900/20 text-blue-700 dark:text-blue-400'
                : 'text-gray-600 dark:text-gray-400 hover:bg-gray-100 dark:hover:bg-gray-800 hover:text-gray-900 dark:hover:text-gray-200'
            }`}
            title={isCollapsed ? item.label : undefined}
          >
            <span className="shrink-0">{item.icon}</span>
            {!isCollapsed && <span className="truncate">{item.label}</span>}
          </button>
        ))}
      </nav>

      {/* Bottom Area */}
      <div className="px-2 py-3 border-t border-gray-200 dark:border-gray-800 space-y-2">
        {/* Theme Toggle */}
        <button
          onClick={toggleTheme}
          className={`w-full flex items-center gap-3 px-3 py-2 rounded-lg text-sm text-gray-600 dark:text-gray-400 hover:bg-gray-100 dark:hover:bg-gray-800 transition-all duration-150 ${
            isCollapsed ? 'justify-center' : ''
          }`}
          title={isCollapsed ? `Theme: ${themeLabel}` : undefined}
        >
          <span className="shrink-0">{themeIcon}</span>
          {!isCollapsed && <span className="truncate">{themeLabel}</span>}
        </button>

        {/* Collapse Toggle */}
        {!autoCollapsed && (
          <button
            onClick={() => setCollapsed(!collapsed)}
            className={`w-full flex items-center gap-3 px-3 py-2 rounded-lg text-sm text-gray-500 dark:text-gray-500 hover:bg-gray-100 dark:hover:bg-gray-800 transition-all duration-150 ${
              isCollapsed ? 'justify-center' : ''
            }`}
            title={isCollapsed ? 'Expand sidebar' : 'Collapse sidebar'}
          >
            <span className="shrink-0">
              {collapsed ? <ChevronRight size={18} /> : <ChevronLeft size={18} />}
            </span>
            {!isCollapsed && <span className="truncate">Collapse</span>}
          </button>
        )}

        {/* Model Selector */}
        <div className={isCollapsed ? 'px-1' : 'px-1'}>
          <ModelSelector />
        </div>
      </div>
    </aside>
  )
}

export default Sidebar
