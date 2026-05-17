import { vi } from 'vitest'

// Mock electron module for tests
vi.mock('electron', () => ({
  ipcMain: {
    handle: vi.fn(),
    eventNames: vi.fn(() => []),
    on: vi.fn()
  },
  app: {
    getVersion: vi.fn(() => '2.0.0'),
    getPath: vi.fn(() => '/tmp'),
    whenReady: vi.fn(() => Promise.resolve()),
    on: vi.fn()
  },
  BrowserWindow: {
    getAllWindows: vi.fn(() => []),
    getFocusedWindow: vi.fn(() => null),
    fromWebContents: vi.fn(() => null)
  },
  contextBridge: {
    exposeInMainWorld: vi.fn()
  },
  ipcRenderer: {
    invoke: vi.fn(),
    send: vi.fn(),
    on: vi.fn(() => () => {}),
    removeListener: vi.fn()
  },
  dialog: {
    showSaveDialog: vi.fn(() => Promise.resolve({ canceled: false, filePath: '/tmp/test.png' }))
  },
  clipboard: {
    writeImage: vi.fn()
  },
  nativeImage: {
    createFromBuffer: vi.fn(() => ({
      toPNG: vi.fn(() => Buffer.from([])),
      toJPEG: vi.fn(() => Buffer.from([]))
    }))
  },
  safeStorage: {
    isEncryptionAvailable: vi.fn(() => true),
    encryptString: vi.fn((text: string) => Buffer.from(text)),
    decryptString: vi.fn((buffer: Buffer) => buffer.toString())
  },
  Tray: vi.fn(),
  Menu: {
    buildFromTemplate: vi.fn(() => ({
      popup: vi.fn()
    })),
    setApplicationMenu: vi.fn()
  },
  globalShortcut: {
    register: vi.fn(),
    unregisterAll: vi.fn()
  },
  screen: {
    getPrimaryDisplay: vi.fn(() => ({
      workAreaSize: { width: 1920, height: 1080 }
    }))
  }
}))
