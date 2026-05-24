import React from 'react'
import { useSettingsStore } from '../../stores/settingsStore'

export const SystemSettings: React.FC = () => {
  const { config, updateSystem } = useSettingsStore()

  if (!config) return null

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
          value={config.system.autoSaveInterval}
          onChange={(e) => updateSystem({ autoSaveInterval: parseInt(e.target.value) })}
          className="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:ring-2 focus:ring-blue-500"
        />
      </div>

      <div>
        <label className="block text-sm font-medium text-gray-700 mb-2">
          Startup Behavior
        </label>
        <select
          value={config.system.startupBehavior}
          onChange={(e) => updateSystem({ startupBehavior: e.target.value as any })}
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
          value={config.system.defaultDataDirectory}
          onChange={(e) => updateSystem({ defaultDataDirectory: e.target.value })}
          placeholder="Leave empty for default"
          className="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:ring-2 focus:ring-blue-500"
        />
      </div>

      <div className="flex items-center">
        <input
          type="checkbox"
          id="telemetry"
          checked={config.system.telemetryEnabled}
          onChange={(e) => updateSystem({ telemetryEnabled: e.target.checked })}
          className="w-4 h-4 text-blue-600 border-gray-300 rounded focus:ring-blue-500"
        />
        <label htmlFor="telemetry" className="ml-2 text-sm text-gray-700">
          Enable Anonymous Usage Telemetry
        </label>
      </div>
    </div>
  )
}
