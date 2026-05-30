import React, { useRef } from 'react'
import { useSettingsStore } from '../../stores/settingsStore'
import { useSettingsBindings } from '../../hooks/useSettingsBindings'

export const ThemeSettings: React.FC = () => {
  const { config, updateTheme } = useSettingsStore()
  const { saveTheme } = useSettingsBindings()
  const saveTimeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null)

  const theme = config?.theme || {
    colorScheme: 'system',
    fontSize: 'medium',
    density: 'comfortable',
    accentColor: '#3b82f6',
  }

  const handleChange = (updates: Partial<typeof theme>) => {
    updateTheme(updates)
    if (saveTimeoutRef.current) {
      clearTimeout(saveTimeoutRef.current)
    }
    saveTimeoutRef.current = setTimeout(() => {
      const currentTheme = useSettingsStore.getState().config?.theme
      saveTheme({ ...currentTheme, ...updates })
      saveTimeoutRef.current = null
    }, 500)
  }

  return (
    <div className="space-y-6">
      <h3 className="text-lg font-semibold text-gray-800">Theme Settings</h3>

      <div>
        <label className="block text-sm font-medium text-gray-700 mb-2">
          Color Scheme
        </label>
        <select
          value={theme.colorScheme}
          onChange={(e) => handleChange({ colorScheme: e.target.value as any })}
          className="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:ring-2 focus:ring-blue-500"
        >
          <option value="light">Light</option>
          <option value="dark">Dark</option>
          <option value="system">System</option>
        </select>
      </div>

      <div>
        <label className="block text-sm font-medium text-gray-700 mb-2">
          Font Size
        </label>
        <select
          value={theme.fontSize}
          onChange={(e) => handleChange({ fontSize: e.target.value as any })}
          className="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:ring-2 focus:ring-blue-500"
        >
          <option value="small">Small</option>
          <option value="medium">Medium</option>
          <option value="large">Large</option>
        </select>
      </div>

      <div>
        <label className="block text-sm font-medium text-gray-700 mb-2">
          Density
        </label>
        <select
          value={theme.density}
          onChange={(e) => handleChange({ density: e.target.value as any })}
          className="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:ring-2 focus:ring-blue-500"
        >
          <option value="compact">Compact</option>
          <option value="comfortable">Comfortable</option>
        </select>
      </div>

      <div>
        <label className="block text-sm font-medium text-gray-700 mb-2">
          Accent Color
        </label>
        <input
          type="color"
          value={theme.accentColor}
          onChange={(e) => handleChange({ accentColor: e.target.value })}
          className="w-full h-10 border border-gray-300 rounded cursor-pointer"
        />
      </div>
    </div>
  )
}
