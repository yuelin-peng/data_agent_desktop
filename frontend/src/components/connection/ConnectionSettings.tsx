import { useState, useCallback } from 'react';
import { Settings, Shield, Database, Clock, Hash, Zap, Gauge, RefreshCw } from 'lucide-react';

export interface SamplingConfigUI {
  enabled: boolean;
  maxRowsPerTable: number;
  maxEnumValues: number;
  piiFilterLevel: 'strict' | 'moderate' | 'off';
  timeoutSeconds: number;
}

export interface RelevanceConfigUI {
  enabled: boolean;
  timeoutSeconds: number;
  cacheMaxEntries: number;
  cacheTTLSeconds: number;
  maxRetries: number;
  retryBackoffMs: number;
  circuitBreakerThreshold: number;
  circuitBreakerResetSeconds: number;
  enableConfidenceScoring: boolean;
  enableFewShotPrompts: boolean;
}

export interface ConnectionConfigUI {
  sampling: SamplingConfigUI;
  relevance: RelevanceConfigUI;
}

interface ConnectionSettingsProps {
  initialConfig?: ConnectionConfigUI;
  onChange?: (config: ConnectionConfigUI) => void;
}

const defaultSamplingConfig: SamplingConfigUI = {
  enabled: true,
  maxRowsPerTable: 100,
  maxEnumValues: 50,
  piiFilterLevel: 'moderate',
  timeoutSeconds: 30,
};

const defaultRelevanceConfig: RelevanceConfigUI = {
  enabled: true,
  timeoutSeconds: 10,
  cacheMaxEntries: 1000,
  cacheTTLSeconds: 300,
  maxRetries: 2,
  retryBackoffMs: 1000,
  circuitBreakerThreshold: 5,
  circuitBreakerResetSeconds: 30,
  enableConfidenceScoring: true,
  enableFewShotPrompts: true,
};

const defaultConfig: ConnectionConfigUI = {
  sampling: defaultSamplingConfig,
  relevance: defaultRelevanceConfig,
};

export default function ConnectionSettings({ initialConfig, onChange }: ConnectionSettingsProps) {
  const [config, setConfig] = useState<ConnectionConfigUI>(initialConfig || defaultConfig);

  const updateSampling = useCallback(
    (updates: Partial<SamplingConfigUI>) => {
      const newConfig = {
        ...config,
        sampling: { ...config.sampling, ...updates },
      };
      setConfig(newConfig);
      onChange?.(newConfig);
    },
    [config, onChange]
  );

  const updateRelevance = useCallback(
    (updates: Partial<RelevanceConfigUI>) => {
      const newConfig = {
        ...config,
        relevance: { ...config.relevance, ...updates },
      };
      setConfig(newConfig);
      onChange?.(newConfig);
    },
    [config, onChange]
  );

  return (
    <div className="bg-white rounded-lg border border-gray-200 p-6 space-y-6">
      <div className="flex items-center gap-2 pb-4 border-b border-gray-100">
        <Settings className="w-5 h-5 text-gray-600" />
        <h3 className="text-lg font-semibold text-gray-900">Connection Settings</h3>
      </div>

      {/* Data Sampling Section */}
      <div className="space-y-4">
        <h4 className="text-sm font-semibold text-gray-800">Data Sampling</h4>
        
        {/* Sampling Toggle */}
        <div className="flex items-center justify-between">
          <div className="space-y-1">
            <label className="text-sm font-medium text-gray-700">Enable Data Sampling</label>
            <p className="text-xs text-gray-500">
              Sample data from tables to improve SQL generation accuracy
            </p>
          </div>
          <button
            type="button"
            onClick={() => updateSampling({ enabled: !config.sampling.enabled })}
            className={`relative inline-flex h-6 w-11 items-center rounded-full transition-colors ${
              config.sampling.enabled ? 'bg-blue-600' : 'bg-gray-200'
            }`}
            aria-pressed={config.sampling.enabled}
          >
            <span
              className={`inline-block h-4 w-4 transform rounded-full bg-white transition-transform ${
                config.sampling.enabled ? 'translate-x-6' : 'translate-x-1'
              }`}
            />
          </button>
        </div>

        {config.sampling.enabled && (
          <div className="space-y-5 pl-4 border-l-2 border-blue-100">
            {/* PII Filter Level */}
            <div className="space-y-2">
              <div className="flex items-center gap-2">
                <Shield className="w-4 h-4 text-gray-500" />
                <label className="text-sm font-medium text-gray-700">PII Filter Level</label>
              </div>
              <select
                value={config.sampling.piiFilterLevel}
                onChange={(e) => updateSampling({ piiFilterLevel: e.target.value as 'strict' | 'moderate' | 'off' })}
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

            {/* Max Rows */}
            <div className="space-y-2">
              <div className="flex items-center gap-2">
                <Database className="w-4 h-4 text-gray-500" />
                <label className="text-sm font-medium text-gray-700">Max Rows Per Table</label>
              </div>
              <input
                type="number"
                min={1}
                max={1000}
                value={config.sampling.maxRowsPerTable}
                onChange={(e) => updateSampling({ maxRowsPerTable: parseInt(e.target.value, 10) || 100 })}
                className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
              />
              <p className="text-xs text-gray-500">Maximum number of rows to sample from each table (1-1000)</p>
            </div>

            {/* Max Enum Values */}
            <div className="space-y-2">
              <div className="flex items-center gap-2">
                <Hash className="w-4 h-4 text-gray-500" />
                <label className="text-sm font-medium text-gray-700">Max Enum Values</label>
              </div>
              <input
                type="number"
                min={1}
                max={200}
                value={config.sampling.maxEnumValues}
                onChange={(e) => updateSampling({ maxEnumValues: parseInt(e.target.value, 10) || 50 })}
                className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
              />
              <p className="text-xs text-gray-500">Maximum distinct values to collect per enum column (1-200)</p>
            </div>

            {/* Sampling Timeout */}
            <div className="space-y-2">
              <div className="flex items-center gap-2">
                <Clock className="w-4 h-4 text-gray-500" />
                <label className="text-sm font-medium text-gray-700">Sampling Timeout (seconds)</label>
              </div>
              <input
                type="number"
                min={1}
                max={300}
                value={config.sampling.timeoutSeconds}
                onChange={(e) => updateSampling({ timeoutSeconds: parseInt(e.target.value, 10) || 30 })}
                className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
              />
              <p className="text-xs text-gray-500">Maximum time to spend sampling each table (1-300 seconds)</p>
            </div>
          </div>
        )}
      </div>

      {/* Relevance Filtering Section */}
      <div className="space-y-4 pt-4 border-t border-gray-100">
        <h4 className="text-sm font-semibold text-gray-800">Relevance Filtering</h4>
        
        {/* Relevance Toggle */}
        <div className="flex items-center justify-between">
          <div className="space-y-1">
            <label className="text-sm font-medium text-gray-700">Enable LLM Relevance Filtering</label>
            <p className="text-xs text-gray-500">
              Use LLM to identify relevant tables directly from schema (no keyword pre-filtering)
            </p>
          </div>
          <button
            type="button"
            onClick={() => updateRelevance({ enabled: !config.relevance.enabled })}
            className={`relative inline-flex h-6 w-11 items-center rounded-full transition-colors ${
              config.relevance.enabled ? 'bg-green-600' : 'bg-gray-200'
            }`}
            aria-pressed={config.relevance.enabled}
          >
            <span
              className={`inline-block h-4 w-4 transform rounded-full bg-white transition-transform ${
                config.relevance.enabled ? 'translate-x-6' : 'translate-x-1'
              }`}
            />
          </button>
        </div>

        {config.relevance.enabled && (
          <div className="space-y-5 pl-4 border-l-2 border-green-100">
            {/* Relevance Timeout */}
            <div className="space-y-2">
              <div className="flex items-center gap-2">
                <Zap className="w-4 h-4 text-gray-500" />
                <label className="text-sm font-medium text-gray-700">Relevance Timeout (seconds)</label>
              </div>
              <input
                type="number"
                min={1}
                max={60}
                value={config.relevance.timeoutSeconds}
                onChange={(e) => updateRelevance({ timeoutSeconds: parseInt(e.target.value, 10) || 10 })}
                className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-green-500 focus:outline-none focus:ring-1 focus:ring-green-500"
              />
              <p className="text-xs text-gray-500">Maximum time for LLM relevance assessment (1-60 seconds)</p>
            </div>

            {/* Cache Settings */}
            <div className="space-y-2">
              <div className="flex items-center gap-2">
                <Database className="w-4 h-4 text-gray-500" />
                <label className="text-sm font-medium text-gray-700">Cache Max Entries</label>
              </div>
              <input
                type="number"
                min={1}
                max={10000}
                value={config.relevance.cacheMaxEntries}
                onChange={(e) => updateRelevance({ cacheMaxEntries: parseInt(e.target.value, 10) || 1000 })}
                className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-green-500 focus:outline-none focus:ring-1 focus:ring-green-500"
              />
              <p className="text-xs text-gray-500">Maximum cached relevance results (1-10000)</p>
            </div>

            <div className="space-y-2">
              <div className="flex items-center gap-2">
                <Clock className="w-4 h-4 text-gray-500" />
                <label className="text-sm font-medium text-gray-700">Cache TTL (seconds)</label>
              </div>
              <input
                type="number"
                min={1}
                max={3600}
                value={config.relevance.cacheTTLSeconds}
                onChange={(e) => updateRelevance({ cacheTTLSeconds: parseInt(e.target.value, 10) || 300 })}
                className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-green-500 focus:outline-none focus:ring-1 focus:ring-green-500"
              />
              <p className="text-xs text-gray-500">Cache entry lifetime in seconds (1-3600)</p>
            </div>

            {/* Retry Settings */}
            <div className="space-y-2">
              <div className="flex items-center gap-2">
                <RefreshCw className="w-4 h-4 text-gray-500" />
                <label className="text-sm font-medium text-gray-700">Max Retries</label>
              </div>
              <input
                type="number"
                min={0}
                max={5}
                value={config.relevance.maxRetries}
                onChange={(e) => updateRelevance({ maxRetries: parseInt(e.target.value, 10) || 2 })}
                className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-green-500 focus:outline-none focus:ring-1 focus:ring-green-500"
              />
              <p className="text-xs text-gray-500">Number of retries on LLM failure (0-5)</p>
            </div>

            {/* Circuit Breaker */}
            <div className="space-y-2">
              <div className="flex items-center gap-2">
                <Gauge className="w-4 h-4 text-gray-500" />
                <label className="text-sm font-medium text-gray-700">Circuit Breaker Threshold</label>
              </div>
              <input
                type="number"
                min={1}
                max={20}
                value={config.relevance.circuitBreakerThreshold}
                onChange={(e) => updateRelevance({ circuitBreakerThreshold: parseInt(e.target.value, 10) || 5 })}
                className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-green-500 focus:outline-none focus:ring-1 focus:ring-green-500"
              />
              <p className="text-xs text-gray-500">Consecutive failures before disabling LLM calls (1-20)</p>
            </div>

            {/* Features */}
            <div className="flex items-center justify-between">
              <div className="space-y-1">
                <label className="text-sm font-medium text-gray-700">Confidence Scoring</label>
                <p className="text-xs text-gray-500">Show confidence level for table selections</p>
              </div>
              <button
                type="button"
                onClick={() => updateRelevance({ enableConfidenceScoring: !config.relevance.enableConfidenceScoring })}
                className={`relative inline-flex h-6 w-11 items-center rounded-full transition-colors ${
                  config.relevance.enableConfidenceScoring ? 'bg-green-600' : 'bg-gray-200'
                }`}
              >
                <span
                  className={`inline-block h-4 w-4 transform rounded-full bg-white transition-transform ${
                    config.relevance.enableConfidenceScoring ? 'translate-x-6' : 'translate-x-1'
                  }`}
                />
              </button>
            </div>

            <div className="flex items-center justify-between">
              <div className="space-y-1">
                <label className="text-sm font-medium text-gray-700">Few-Shot Prompts</label>
                <p className="text-xs text-gray-500">Include examples in LLM prompts for better accuracy</p>
              </div>
              <button
                type="button"
                onClick={() => updateRelevance({ enableFewShotPrompts: !config.relevance.enableFewShotPrompts })}
                className={`relative inline-flex h-6 w-11 items-center rounded-full transition-colors ${
                  config.relevance.enableFewShotPrompts ? 'bg-green-600' : 'bg-gray-200'
                }`}
              >
                <span
                  className={`inline-block h-4 w-4 transform rounded-full bg-white transition-transform ${
                    config.relevance.enableFewShotPrompts ? 'translate-x-6' : 'translate-x-1'
                  }`}
                />
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
