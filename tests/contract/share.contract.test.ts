import { describe, test, expect, vi } from 'vitest'

const registeredHandlers: string[] = []

vi.mock("wails", () => ({
  EventsOn: vi.fn(),
  EventsOff: vi.fn(),
})) => ({
  ipcMain: {
    handle: vi.fn((channel: string) => {
      registeredHandlers.push(channel)
    }),
    eventNames: vi.fn(() => registeredHandlers),
    on: vi.fn()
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
  }
}))

import { DA_SHARE } from '../../src/main/ipc/channels'
import { registerShareHandlers } from '../../src/main/ipc/handlers/share'

describe('da:share IPC contract', () => {
  test('registers all required handlers', () => {
    registerShareHandlers()

    const sharePrefix = `${DA_SHARE}:`
    const expectedHandlers = [
      `${sharePrefix}captureImage`,
      `${sharePrefix}saveToFile`,
      `${sharePrefix}copyToClipboard`,
    ]
    
    for (const handler of expectedHandlers) {
      expect(registeredHandlers).toContain(handler)
    }
  })
})
