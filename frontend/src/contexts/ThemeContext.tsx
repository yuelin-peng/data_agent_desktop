import React, { createContext, useContext, useEffect, useState } from 'react'

type Theme = 'light' | 'dark' | 'system'

interface ThemeContextType {
  theme: Theme
  resolvedTheme: 'light' | 'dark'
  setTheme: (theme: Theme) => void
  toggleTheme: () => void
}

const ThemeContext = createContext<ThemeContextType>({
  theme: 'system',
  resolvedTheme: 'light',
  setTheme: () => {},
  toggleTheme: () => {},
})

function getSystemTheme(): 'light' | 'dark' {
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

export const ThemeProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [theme, setThemeState] = useState<Theme>(() => {
    return (localStorage.getItem('theme') as Theme) || 'system'
  })

  const resolvedTheme = theme === 'system' ? getSystemTheme() : theme

  // Load theme from config on mount
  useEffect(() => {
    const loadThemeFromConfig = async () => {
      try {
        // @ts-ignore - Wails runtime will be available
        if (window.go?.app?.App?.GetConfig) {
          // @ts-ignore
          const config = await window.go.app.App.GetConfig()
          if (config?.theme?.colorScheme) {
            const configTheme = config.theme.colorScheme as Theme
            setThemeState(configTheme)
          }
        }
      } catch (err) {
        console.error('Failed to load theme from config:', err)
      }
    }
    loadThemeFromConfig()
  }, [])

  useEffect(() => {
    const root = document.documentElement
    if (resolvedTheme === 'dark') {
      root.classList.add('dark')
    } else {
      root.classList.remove('dark')
    }
    localStorage.setItem('theme', theme)
  }, [theme, resolvedTheme])

  useEffect(() => {
    const media = window.matchMedia('(prefers-color-scheme: dark)')
    const handler = () => {
      if (theme === 'system') {
        // Force re-render by toggling state
        setThemeState('system')
      }
    }
    media.addEventListener('change', handler)
    return () => media.removeEventListener('change', handler)
  }, [theme])

  const setTheme = (t: Theme) => {
    setThemeState(t)
    // Also save to config if possible
    try {
      // @ts-ignore
      if (window.go?.app?.App?.UpdateTheme) {
        // @ts-ignore
        window.go.app.App.UpdateTheme({ colorScheme: t })
      }
    } catch (err) {
      console.error('Failed to save theme to config:', err)
    }
  }

  const toggleTheme = () => {
    setThemeState(prev => {
      if (prev === 'light') return 'dark'
      if (prev === 'dark') return 'system'
      return 'light'
    })
  }

  return (
    <ThemeContext.Provider value={{ theme, resolvedTheme, setTheme, toggleTheme }}>
      {children}
    </ThemeContext.Provider>
  )
}

export const useTheme = () => useContext(ThemeContext)
