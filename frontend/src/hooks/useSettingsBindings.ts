import { useEffect } from 'react'
import { useSettingsStore } from '../stores/settingsStore'

export function useSettingsBindings() {
  const { setConfig, updateTheme, updateLLM, updateSystem } = useSettingsStore()

  useEffect(() => {
    const loadSettings = async () => {
      try {
        // @ts-ignore - Wails bindings
        if (window.go?.app?.App?.GetConfig) {
          // @ts-ignore
          const config = await window.go.app.App.GetConfig()
          setConfig(config)
        }
      } catch (err) {
        console.error('Failed to load settings:', err)
      }
    }

    loadSettings()
  }, [setConfig])

  const saveTheme = async (theme: any) => {
    try {
      // @ts-ignore
      if (window.go?.app?.App?.UpdateTheme) {
        // @ts-ignore
        await window.go.app.App.UpdateTheme(theme)
        updateTheme(theme)
      }
    } catch (err) {
      console.error('Failed to save theme:', err)
    }
  }

  const saveLLM = async (llm: any) => {
    try {
      // @ts-ignore
      if (window.go?.app?.App?.UpdateLLM) {
        // @ts-ignore
        await window.go.app.App.UpdateLLM(llm)
        updateLLM(llm)
      }
    } catch (err) {
      console.error('Failed to save LLM settings:', err)
    }
  }

  const saveSystem = async (system: any) => {
    try {
      // @ts-ignore
      if (window.go?.app?.App?.UpdateSystem) {
        // @ts-ignore
        await window.go.app.App.UpdateSystem(system)
        updateSystem(system)
      }
    } catch (err) {
      console.error('Failed to save system settings:', err)
    }
  }

  return { saveTheme, saveLLM, saveSystem }
}
