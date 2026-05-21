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
  BrowserWindow: {
    fromWebContents: vi.fn(() => ({
      webContents: { send: vi.fn() }
    }))
  }
}))

import { DA_MCP } from '../../src/main/ipc/channels'
import { registerMcpHandlers } from '../../src/main/ipc/handlers/mcp'

describe('da:mcp IPC contract', () => {
  test('registers all required handlers', () => {
    const mockRepo = {
      create: vi.fn(),
      list: vi.fn(),
      update: vi.fn(),
      updateStatus: vi.fn(),
      delete: vi.fn()
    }

    registerMcpHandlers(mockRepo as any)

    const mcpPrefix = `${DA_MCP}:`
    const expectedHandlers = [
      `${mcpPrefix}listServers`,
      `${mcpPrefix}addServer`,
      `${mcpPrefix}updateServer`,
      `${mcpPrefix}deleteServer`,
      `${mcpPrefix}listTools`,
      `${mcpPrefix}listResources`,
    ]
    
    for (const handler of expectedHandlers) {
      expect(registeredHandlers).toContain(handler)
    }
  })
})
