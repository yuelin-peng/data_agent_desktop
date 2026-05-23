import { useState, useCallback } from 'react';
import { Settings, Shield, Database, Clock, Hash } from 'lucide-react';

export interface SamplingConfigUI {
  enabled: boolean;
  maxRowsPerTable: number;
  maxEnumValues: number;
  piiFilterLevel: 'strict' | 'moderate' | 'off';
  timeoutSeconds: number;
}

interface ConnectionSettingsProps {
  initialConfig?: SamplingConfigUI;
  onChange?: (config: SamplingConfigUI) => void;
}

const defaultConfig: SamplingConfigUI = {
  enabled: true,
  maxRowsPerTable: 100,
  maxEnumValues: 50,
  piiFilterLevel: 'moderate',
  timeoutSeconds: 30,
};

export default function ConnectionSettings({ initialConfig, onChange }: ConnectionSettingsProps) {
  const [config, setConfig] = useState<SamplingConfigUI>(initialConfig || defaultConfig);

  const updateConfig = useCallback(
    (updates: Partial<SamplingConfigUI>) => {
      const newConfig = { ...config, ...updates };
      setConfig(newConfig);
      onChange?.(newConfig);
    },
    [config, onChange]
  );

  return (
    <div className="bg-white rounded-lg border border-gray-200 p-6 space-y-6">
      <div className="flex items-center gap-2 pb-4 border-b border-gray-100">
        <Settings className="w-5 h-5 text-gray-600" />
        <h3 className="text-lg font-semibold text-gray-900">Data Sampling Settings</h3>
      </div>

      {/* T014: Sampling Toggle */}
      <div className="flex items-center justify-between">
        <div className="space-y-1">
          <label className="text-sm font-medium text-gray-700">Enable Data Sampling</label>
          <p className="text-xs text-gray-500">
            Sample data from tables to improve SQL generation accuracy
          </p>
        </div>
        <button
          type="button"
          onClick={() => updateConfig({ enabled: !config.enabled })}
          className={`relative inline-flex h-6 w-11 items-center rounded-full transition-colors ${
            config.enabled ? 'bg-blue-600' : 'bg-gray-200'
          }`}
          aria-pressed={config.enabled}
        >
          <span
            className={`inline-block h-4 w-4 transform rounded-full bg-white transition-transform ${
              config.enabled ? 'translate-x-6' : 'translate-x-1'
            }`}
          />
        </button>
      </div>

      {config.enabled && (
        <div className="space-y-5 pl-4 border-l-2 border-blue-100">
          {/* T024: PII Filter Level */}
          <div className="space-y-2">
            <div className="flex items-center gap-2">
              <Shield className="w-4 h-4 text-gray-500" />
              <label className="text-sm font-medium text-gray-700">PII Filter Level</label>
            </div>
            <select
              value={config.piiFilterLevel}
              onChange={(e) => updateConfig({ piiFilterLevel: e.target.value as 'strict' | 'moderate' | 'off' })}
              className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
            >
              <option value="strict">Strict — Exclude all potentially sensitive columns</option>
              <option value="moderate">Moderate — Mask known PII patterns (email, phone, SSN)</option>
              <option value="off">Off — No PII filtering</option>
            </select>
            <p className="text-xs text-gray-500">
              Controls how personally identifiable information is handled during sampling
            </p>
          </div>

          {/* T025: Max Rows */}
          <div className="space-y-2">
            <div className="flex items-center gap-2">
              <Database className="w-4 h-4 text-gray-500" />
              <label className="text-sm font-medium text-gray-700">Max Rows Per Table</label>
            </div>
            <input
              type="number"
              min={1}
              max={1000}
              value={config.maxRowsPerTable}
              onChange={(e) => updateConfig({ maxRowsPerTable: parseInt(e.target.value, 10) || 100 })}
              className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
            />
            <p className="text-xs text-gray-500">Maximum number of rows to sample from each table (1-1000)</p>
          </div>

          {/* T025: Max Enum Values */}
          <div className="space-y-2">
            <div className="flex items-center gap-2">
              <Hash className="w-4 h-4 text-gray-500" />
              <label className="text-sm font-medium text-gray-700">Max Enum Values</label>
            </div>
            <input
              type="number"
              min={1}
              max={200}
              value={config.maxEnumValues}
              onChange={(e) => updateConfig({ maxEnumValues: parseInt(e.target.value, 10) || 50 })}
              className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
            />
            <p className="text-xs text-gray-500">Maximum distinct values to collect per enum column (1-200)</p>
          </div>

          {/* T025: Timeout */}
          <div className="space-y-2">
            <div className="flex items-center gap-2">
              <Clock className="w-4 h-4 text-gray-500" />
              <label className="text-sm font-medium text-gray-700">Sampling Timeout (seconds)</label>
            </div>
            <input
              type="number"
              min={1}
              max={300}
              value={config.timeoutSeconds}
              onChange={(e) => updateConfig({ timeoutSeconds: parseInt(e.target.value, 10) || 30 })}
              className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
            />
            <p className="text-xs text-gray-500">Maximum time to spend sampling each table (1-300 seconds)</p>
          </div>
        </div>
      )}
    </div>
  );
}
