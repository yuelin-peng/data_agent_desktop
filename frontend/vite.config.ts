import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import path from 'path'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },
  server: {
    port: 5173,
  },
  build: {
    outDir: 'dist',
    sourcemap: true,
    chunkSizeWarningLimit: 1200,
    rollupOptions: {
      output: {
        manualChunks: {
          // Core framework
          'vendor-react': ['react', 'react-dom'],
          // Wails runtime + bindings
          'vendor-wails': ['@wailsio/runtime'],
          // Charting library (the largest dependency)
          'vendor-charts': ['echarts', 'echarts-for-react'],
          // Icons
          'vendor-icons': ['lucide-react'],
        },
      },
    },
  },
})
