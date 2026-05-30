import React, { createContext, useContext, useEffect } from 'react'
import { useSettingsStore } from '../stores/settingsStore'

type Theme = 'light' | 'dark' | 'system'

interface ThemeContextType {
  theme: Theme
  resolvedTheme: 'light' | 'dark'
  setTheme: (theme: Theme) => Promise<void>
  toggleTheme: () => void
}

const ThemeContext = createContext<ThemeContextType>({
  theme: 'system',
  resolvedTheme: 'light',
  setTheme: async () => {},
  toggleTheme: () => {},
})

function getSystemTheme(): 'light' | 'dark' {
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

export const ThemeProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const storeColorScheme = useSettingsStore((state) => state.config?.theme?.colorScheme)
  const updateTheme = useSettingsStore((state) => state.updateTheme)

  const theme = (storeColorScheme as Theme) || 'system'
  const resolvedTheme = theme === 'system' ? getSystemTheme() : theme

  // Apply or remove the dark class on <html>
  useEffect(() => {
    const root = document.documentElement
    if (resolvedTheme === 'dark') {
      root.classList.add('dark')
    } else {
      root.classList.remove('dark')
    }
  }, [resolvedTheme])

  // Listen for OS color scheme changes when in system mode
  useEffect(() => {
    const media = window.matchMedia('(prefers-color-scheme: dark)')
    const handler = () => {
      if (theme === 'system') {
        // Trigger re-render by touching the store
        updateTheme({ colorScheme: 'system' })
      }
    }
    media.addEventListener('change', handler)
    return () => media.removeEventListener('change', handler)
  }, [theme, updateTheme])

  const setTheme = async (t: Theme) => {
    updateTheme({ colorScheme: t })
    try {
      // @ts-ignore
      if (window.go?.app?.App?.UpdateTheme) {
        const currentTheme = useSettingsStore.getState().config?.theme
        // @ts-ignore
        await window.go.app.App.UpdateTheme({
          color_scheme: t,
          font_size: currentTheme?.fontSize || 'medium',
          density: currentTheme?.density || 'comfortable',
          accent_color: currentTheme?.accentColor || '#3b82f6',
        })
      }
    } catch (err) {
      console.error('Failed to save theme to config:', err)
    }
  }

  const toggleTheme = () => {
    const next = theme === 'light' ? 'dark' : theme === 'dark' ? 'system' : 'light'
    setTheme(next)
  }

  return (
    <ThemeContext.Provider value={{ theme, resolvedTheme, setTheme, toggleTheme }}>
      {children}
    </ThemeContext.Provider>
  )
}

export const useTheme = () => useContext(ThemeContext)
