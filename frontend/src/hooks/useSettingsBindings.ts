import { useEffect } from 'react'
import { useSettingsStore, type AppConfig, type ThemeConfig, type LLMConfig, type SystemConfig } from '../stores/settingsStore'

// Convert backend snake_case config to frontend camelCase
function normalizeConfig(backend: any): AppConfig {
  return {
    version: backend.version,
    theme: backend.theme
      ? {
          colorScheme: backend.theme.color_scheme,
          fontSize: backend.theme.font_size,
          density: backend.theme.density,
          accentColor: backend.theme.accent_color,
        }
      : null,
    llm: backend.llm
      ? {
          defaultModel: backend.llm.default_model,
          temperature: backend.llm.temperature,
          maxTokens: backend.llm.max_tokens,
          provider: backend.llm.provider,
        }
      : null,
    system: backend.system
      ? {
          autoSaveInterval: backend.system.auto_save_interval,
          startupBehavior: backend.system.startup_behavior,
          defaultDataDirectory: backend.system.default_data_directory,
          telemetryEnabled: backend.system.telemetry_enabled,
        }
      : null,
  } as AppConfig
}

// Convert frontend camelCase theme to backend snake_case
function toBackendTheme(theme: ThemeConfig) {
  return {
    color_scheme: theme.colorScheme,
    font_size: theme.fontSize,
    density: theme.density,
    accent_color: theme.accentColor,
  }
}

// Convert frontend camelCase LLM config to backend snake_case
function toBackendLLM(llm: LLMConfig) {
  return {
    default_model: llm.defaultModel,
    temperature: llm.temperature,
    max_tokens: llm.maxTokens,
    provider: llm.provider,
  }
}

// Convert frontend camelCase system config to backend snake_case
function toBackendSystem(system: SystemConfig) {
  return {
    auto_save_interval: system.autoSaveInterval,
    startup_behavior: system.startupBehavior,
    default_data_directory: system.defaultDataDirectory,
    telemetry_enabled: system.telemetryEnabled,
  }
}

export function useSettingsBindings() {
  const { setConfig, updateTheme, updateLLM, updateSystem } = useSettingsStore()

  useEffect(() => {
    const loadSettings = async () => {
      // Skip loading if we already have config in memory
      const existing = useSettingsStore.getState().config
      if (existing) {
        return
      }
      try {
        // @ts-ignore - Wails bindings
        if (window.go?.app?.App?.GetConfig) {
          // @ts-ignore
          const rawConfig = await window.go.app.App.GetConfig()
          setConfig(normalizeConfig(rawConfig))
        }
      } catch (err) {
        console.error('Failed to load settings:', err)
      }
    }

    loadSettings()
  }, [setConfig])

  const saveTheme = async (theme: ThemeConfig) => {
    try {
      // @ts-ignore
      if (window.go?.app?.App?.UpdateTheme) {
        // @ts-ignore
        await window.go.app.App.UpdateTheme(toBackendTheme(theme))
        updateTheme(theme)
      }
    } catch (err) {
      console.error('Failed to save theme:', err)
    }
  }

  const saveLLM = async (llm: LLMConfig) => {
    try {
      // @ts-ignore
      if (window.go?.app?.App?.UpdateLLM) {
        // @ts-ignore
        await window.go.app.App.UpdateLLM(toBackendLLM(llm))
        updateLLM(llm)
      }
    } catch (err) {
      console.error('Failed to save LLM settings:', err)
    }
  }

  const saveSystem = async (system: SystemConfig) => {
    try {
      // @ts-ignore
      if (window.go?.app?.App?.UpdateSystem) {
        // @ts-ignore
        await window.go.app.App.UpdateSystem(toBackendSystem(system))
        updateSystem(system)
      }
    } catch (err) {
      console.error('Failed to save system settings:', err)
    }
  }

  return { saveTheme, saveLLM, saveSystem }
}
