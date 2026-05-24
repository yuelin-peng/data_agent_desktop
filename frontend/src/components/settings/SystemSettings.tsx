import React from 'react'
import { useSettingsStore } from '../../stores/settingsStore'
import { useSettingsBindings } from '../../hooks/useSettingsBindings'

export const SystemSettings: React.FC = () => {
  const { config, updateSystem } = useSettingsStore()
  const { saveSystem } = useSettingsBindings()

  const system = config?.system || {
    autoSaveInterval: 5,
    startupBehavior: 'welcome',
    defaultDataDirectory: '',
    telemetryEnabled: false,
  }

  const handleChange = (updates: Partial<typeof system>) => {
    updateSystem(updates)
    const timeout = setTimeout(() => {
      saveSystem({ ...system, ...updates })
    }, 500)
    return () => clearTimeout(timeout)
  }

  return (
    <div className="space-y-6">
      <h3 className="text-lg font-semibold text-gray-800">System Settings</h3>

      <div>
        <label className="block text-sm font-medium text-gray-700 mb-2">
          Auto-Save Interval (seconds)
        </label>
        <input
          type="number"
          min="1"
          max="60"
          value={system.autoSaveInterval}
          onChange={(e) => handleChange({ autoSaveInterval: parseInt(e.target.value) })}
          className="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:ring-2 focus:ring-blue-500"
        />
      </div>

      <div>
        <label className="block text-sm font-medium text-gray-700 mb-2">
          Startup Behavior
        </label>
        <select
          value={system.startupBehavior}
          onChange={(e) => handleChange({ startupBehavior: e.target.value as any })}
          className="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:ring-2 focus:ring-blue-500"
        >
          <option value="last_session">Restore Last Session</option>
          <option value="new_session">Start New Session</option>
          <option value="welcome">Show Welcome Screen</option>
        </select>
      </div>

      <div>
        <label className="block text-sm font-medium text-gray-700 mb-2">
          Default Data Directory
        </label>
        <input
          type="text"
          value={system.defaultDataDirectory}
          onChange={(e) => handleChange({ defaultDataDirectory: e.target.value })}
          placeholder="Leave empty for default"
          className="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:ring-2 focus:ring-blue-500"
        />
      </div>

      <div className="flex items-center">
        <input
          type="checkbox"
          id="telemetry"
          checked={system.telemetryEnabled}
          onChange={(e) => handleChange({ telemetryEnabled: e.target.checked })}
          className="w-4 h-4 text-blue-600 border-gray-300 rounded focus:ring-blue-500"
        />
        <label htmlFor="telemetry" className="ml-2 text-sm text-gray-700">
          Enable Anonymous Usage Telemetry
        </label>
      </div>
    </div>
  )
}
