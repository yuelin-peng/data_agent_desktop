import { app, BrowserWindow, ipcMain, Tray, Menu, nativeImage, globalShortcut, screen } from 'electron'
import path from 'path'
import fs from 'fs'
import { getDatabase, closeDatabase } from './db/connection'
import { initializeSchema } from './db/schema'
import { DbConnectionRepository } from './db/db-connection'
import { registerDbHandlers } from './ipc/handlers/db'
import { registerLlmHandlers } from './ipc/handlers/llm'
import { registerChatHandlers } from './ipc/handlers/chat'
import { registerMcpHandlers } from './ipc/handlers/mcp'
import { registerDashboardHandlers } from './ipc/handlers/dashboard'
import { registerShareHandlers } from './ipc/handlers/share'
import { registerAppHandlers } from './ipc/handlers/app'
import { registerWindowHandlers } from './ipc/handlers/window'
import { AuditLogger } from './security/audit-log'
import { migrateV1ToV2, detectV1Data } from './db/migrations/v1-to-v2'
import { LlmProviderRepository } from './db/llm-provider'
import { ChatSessionRepository } from './db/chat-session'
import { SqlCardRepository } from './db/sql-card'
import { QueryResultRepository } from './db/query-result'
import { McpServerRepository } from './db/mcp-server'
import { DashboardRepository } from './db/dashboard'
import { WidgetRepository } from './db/widget'

const WINDOW_STATE_FILE = path.join(app.getPath('userData'), 'window-state.json')

interface WindowState {
  width: number
  height: number
  x?: number
  y?: number
  maximized: boolean
}

function loadWindowState(): WindowState {
  try {
    if (fs.existsSync(WINDOW_STATE_FILE)) {
      return JSON.parse(fs.readFileSync(WINDOW_STATE_FILE, 'utf-8'))
    }
  } catch {
    // ignore
  }
  return { width: 1280, height: 800, maximized: false }
}

function saveWindowState(win: BrowserWindow): void {
  const bounds = win.getBounds()
  const state: WindowState = {
    width: bounds.width,
    height: bounds.height,
    x: bounds.x,
    y: bounds.y,
    maximized: win.isMaximized()
  }
  try {
    fs.writeFileSync(WINDOW_STATE_FILE, JSON.stringify(state))
  } catch {
    // ignore
  }
}

let mainWindow: BrowserWindow | null = null
let tray: Tray | null = null

function createWindow(): void {
  const state = loadWindowState()
  const primaryDisplay = screen.getPrimaryDisplay()
  const workArea = primaryDisplay.workAreaSize

  // Center window if no saved position or out of bounds
  const x = state.x !== undefined && state.x >= 0 && state.x < workArea.width - 100
    ? state.x
    : Math.round((workArea.width - state.width) / 2)
  const y = state.y !== undefined && state.y >= 0 && state.y < workArea.height - 100
    ? state.y
    : Math.round((workArea.height - state.height) / 2)

  mainWindow = new BrowserWindow({
    width: state.width,
    height: state.height,
    x,
    y,
    minWidth: 1024,
    minHeight: 600,
    titleBarStyle: 'hidden',
    frame: false,
    show: false,
    backgroundColor: '#ffffff',
    webPreferences: {
      contextIsolation: true,
      sandbox: false,
      preload: path.join(__dirname, '../preload/index.js'),
      devTools: true
    }
  })

  // Show window gracefully
  mainWindow.once('ready-to-show', () => {
    mainWindow?.show()
    if (state.maximized) {
      mainWindow?.maximize()
    }
  })

  const loadUrl = process.env.VITE_DEV_SERVER_URL || path.join(__dirname, '../renderer/index.html')
  console.log(`[Main] Loading renderer from: ${loadUrl}`)
  console.log(`[Main] VITE_DEV_SERVER_URL: ${process.env.VITE_DEV_SERVER_URL || '(not set)'}`)

  if (process.env.VITE_DEV_SERVER_URL) {
    mainWindow.loadURL(process.env.VITE_DEV_SERVER_URL)
  } else {
    mainWindow.loadFile(path.join(__dirname, '../renderer/index.html'))
  }

  // Debug: log renderer events
  mainWindow.webContents.on('did-finish-load', () => {
    console.log('[Main] Renderer did-finish-load')
  })

  mainWindow.webContents.on('dom-ready', () => {
    console.log('[Main] Renderer dom-ready')
  })

  mainWindow.webContents.on('did-fail-load', (_event, errorCode, errorDescription, validatedURL) => {
    console.error(`[Main] Renderer did-fail-load: ${errorCode} - ${errorDescription} (URL: ${validatedURL})`)
  })

  mainWindow.webContents.on('render-process-gone', (_event, details) => {
    console.error(`[Main] Renderer process gone: ${details.reason}`)
  })

  mainWindow.webContents.on('console-message', (_event, level, message, line, sourceId) => {
    const prefix = '[Renderer]'
    const formatted = `${prefix} ${sourceId}:${line} — ${message}`
    if (level === 0) console.log(formatted)
    else if (level === 1) console.warn(formatted)
    else console.error(formatted)
  })

  // Open DevTools in dev mode for debugging
  if (process.env.VITE_DEV_SERVER_URL) {
    mainWindow.webContents.openDevTools({ mode: 'detach' })
  }

  // Save window state on change
  mainWindow.on('resize', () => {
    if (mainWindow && !mainWindow.isMaximized()) {
      saveWindowState(mainWindow)
    }
  })

  mainWindow.on('move', () => {
    if (mainWindow && !mainWindow.isMaximized()) {
      saveWindowState(mainWindow)
    }
  })

  mainWindow.on('maximize', () => {
    if (mainWindow) saveWindowState(mainWindow)
  })

  mainWindow.on('unmaximize', () => {
    if (mainWindow) saveWindowState(mainWindow)
  })

  mainWindow.on('closed', () => {
    mainWindow = null
  })
}

function createTray(): void {
  // Create a simple 16x16 tray icon using native canvas
  const trayIcon = nativeImage.createFromNamedImage('NSStatusItemNone', [-1, 0, 0, 1])
    .resize({ width: 16, height: 16 })

  tray = new Tray(trayIcon)
  tray.setToolTip('NextGen Text2SQL Desktop')

  const contextMenu = Menu.buildFromTemplate([
    {
      label: 'Show',
      click: () => {
        if (mainWindow) {
          if (mainWindow.isMinimized()) mainWindow.restore()
          mainWindow.show()
          mainWindow.focus()
        } else {
          createWindow()
        }
      }
    },
    {
      label: 'New Chat',
      accelerator: 'CmdOrCtrl+N',
      click: () => {
        if (mainWindow) {
          mainWindow.show()
          mainWindow.webContents.send('app:new-chat')
        }
      }
    },
    { type: 'separator' },
    {
      label: 'Quit',
      accelerator: 'CmdOrCtrl+Q',
      click: () => {
        app.quit()
      }
    }
  ])

  tray.setContextMenu(contextMenu)

  tray.on('click', () => {
    if (mainWindow) {
      if (mainWindow.isVisible()) {
        mainWindow.hide()
      } else {
        mainWindow.show()
        mainWindow.focus()
      }
    } else {
      createWindow()
    }
  })
}

function createMenu(): void {
  const template: Electron.MenuItemConstructorOptions[] = [
    {
      label: 'File',
      submenu: [
        {
          label: 'New Chat',
          accelerator: 'CmdOrCtrl+N',
          click: () => {
            mainWindow?.webContents.send('app:new-chat')
          }
        },
        {
          label: 'New Dashboard',
          accelerator: 'CmdOrCtrl+Shift+D',
          click: () => {
            mainWindow?.webContents.send('app:new-dashboard')
          }
        },
        { type: 'separator' },
        {
          label: 'Export Dashboard...',
          click: () => {
            mainWindow?.webContents.send('app:export-dashboard')
          }
        },
        {
          label: 'Import Dashboard...',
          click: () => {
            mainWindow?.webContents.send('app:import-dashboard')
          }
        },
        { type: 'separator' },
        {
          label: 'Quit',
          accelerator: process.platform === 'darwin' ? 'Cmd+Q' : 'Ctrl+Q',
          click: () => app.quit()
        }
      ]
    },
    {
      label: 'Edit',
      submenu: [
        { role: 'undo' },
        { role: 'redo' },
        { type: 'separator' },
        { role: 'cut' },
        { role: 'copy' },
        { role: 'paste' },
        { role: 'selectAll' }
      ]
    },
    {
      label: 'View',
      submenu: [
        {
          label: 'Reload',
          accelerator: 'CmdOrCtrl+R',
          click: () => {
            mainWindow?.webContents.reload()
          }
        },
        {
          label: 'Toggle Developer Tools',
          accelerator: 'F12',
          click: () => {
            mainWindow?.webContents.toggleDevTools()
          }
        },
        { type: 'separator' },
        {
          label: 'Actual Size',
          accelerator: 'CmdOrCtrl+0',
          click: () => {
            mainWindow?.webContents.setZoomLevel(0)
          }
        },
        {
          label: 'Zoom In',
          accelerator: 'CmdOrCtrl+Plus',
          click: () => {
            const level = mainWindow?.webContents.getZoomLevel() || 0
            mainWindow?.webContents.setZoomLevel(level + 0.5)
          }
        },
        {
          label: 'Zoom Out',
          accelerator: 'CmdOrCtrl+-',
          click: () => {
            const level = mainWindow?.webContents.getZoomLevel() || 0
            mainWindow?.webContents.setZoomLevel(level - 0.5)
          }
        },
        { type: 'separator' },
        {
          label: 'Toggle Full Screen',
          accelerator: process.platform === 'darwin' ? 'Ctrl+Cmd+F' : 'F11',
          click: () => {
            const fullScreen = mainWindow?.isFullScreen()
            mainWindow?.setFullScreen(!fullScreen)
          }
        }
      ]
    },
    {
      label: 'Window',
      submenu: [
        {
          label: 'Minimize',
          accelerator: 'CmdOrCtrl+M',
          click: () => {
            mainWindow?.minimize()
          }
        },
        {
          label: 'Maximize',
          accelerator: 'CmdOrCtrl+Shift+M',
          click: () => {
            if (mainWindow?.isMaximized()) {
              mainWindow.unmaximize()
            } else {
              mainWindow?.maximize()
            }
          }
        },
        { type: 'separator' },
        {
          label: 'Close',
          accelerator: 'CmdOrCtrl+W',
          click: () => {
            mainWindow?.close()
          }
        }
      ]
    }
  ]

  const menu = Menu.buildFromTemplate(template)
  Menu.setApplicationMenu(menu)
}

function registerGlobalShortcuts(): void {
  // Global shortcut to show/hide app
  globalShortcut.register('CmdOrCtrl+Shift+Space', () => {
    if (mainWindow) {
      if (mainWindow.isVisible() && mainWindow.isFocused()) {
        mainWindow.hide()
      } else {
        mainWindow.show()
        mainWindow.focus()
      }
    }
  })
}

app.whenReady().then(() => {
  const db = getDatabase()
  initializeSchema(db)

  if (detectV1Data()) {
    migrateV1ToV2(db)
  }

  const dbConnectionRepo = new DbConnectionRepository(db)
  const llmRepo = new LlmProviderRepository(db)
  const chatRepo = new ChatSessionRepository(db)
  const sqlCardRepo = new SqlCardRepository(db)
  const queryResultRepo = new QueryResultRepository(db)
  const mcpRepo = new McpServerRepository(db)
  const dashboardRepo = new DashboardRepository(db)
  const widgetRepo = new WidgetRepository(db)
  const auditLogger = new AuditLogger(db)

  registerDbHandlers(dbConnectionRepo)
  registerLlmHandlers(llmRepo)
  registerChatHandlers(chatRepo, sqlCardRepo, queryResultRepo, llmRepo, auditLogger)
  registerMcpHandlers(mcpRepo)
  registerDashboardHandlers(dashboardRepo, widgetRepo)
  registerShareHandlers()
  registerAppHandlers(auditLogger)
  registerWindowHandlers()

  createWindow()
  createTray()
  createMenu()
  registerGlobalShortcuts()

  app.on('activate', () => {
    if (BrowserWindow.getAllWindows().length === 0) {
      createWindow()
    } else if (mainWindow) {
      mainWindow.show()
      mainWindow.focus()
    }
  })

  app.on('before-quit', () => {
    globalShortcut.unregisterAll()
    closeDatabase(db)
  })
})

app.on('window-all-closed', () => {
  if (process.platform !== 'darwin') {
    app.quit()
  }
})

// Prevent multiple instances
const gotTheLock = app.requestSingleInstanceLock()

if (!gotTheLock) {
  app.quit()
} else {
  app.on('second-instance', () => {
    if (mainWindow) {
      if (mainWindow.isMinimized()) mainWindow.restore()
      mainWindow.show()
      mainWindow.focus()
    }
  })
}
