export const theme = {
  colors: {
    primary: '#2563EB',
    background: {
      primary: '#FFFFFF',
      secondary: '#F8FAFC'
    },
    text: {
      primary: '#0F172A',
      secondary: '#475569',
      muted: '#94A3B8'
    },
    border: '#E2E8F0'
  },
  spacing: {
    grid: 8,
    scale: [0, 8, 16, 24, 32, 40, 48, 64, 80, 96, 128]
  },
  typography: {
    fontFamily: "-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif",
    sizes: {
      xs: '0.75rem',
      sm: '0.875rem',
      base: '1rem',
      lg: '1.125rem',
      xl: '1.25rem',
      '2xl': '1.5rem',
      '3xl': '1.875rem'
    }
  }
} as const
