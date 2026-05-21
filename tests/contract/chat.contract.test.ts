import { describe, test, expect, vi } from 'vitest'

// Track registered handlers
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
  }
}))

import { DA_CHAT } from '../../src/main/ipc/channels'
import { registerChatHandlers } from '../../src/main/ipc/handlers/chat'
import { AuditLogger } from '../../src/main/security/audit-log'

describe('da:chat IPC contract', () => {
  test('registers all required handlers', () => {
    const mockRepo = {
      create: vi.fn(),
      list: vi.fn(),
      getById: vi.fn(),
      delete: vi.fn(),
      addMessage: vi.fn()
    }

    registerChatHandlers(
      mockRepo as any,
      mockRepo as any,
      mockRepo as any,
      mockRepo as any,
      new AuditLogger({ prepare: vi.fn() } as any)
    )

    const chatPrefix = `${DA_CHAT}:`
    const expectedHandlers = [
      `${chatPrefix}createSession`,
      `${chatPrefix}listSessions`,
      `${chatPrefix}getSession`,
      `${chatPrefix}deleteSession`,
      `${chatPrefix}sendMessage`,
      `${chatPrefix}executeSql`,
      `${chatPrefix}editSql`,
    ]
    
    for (const handler of expectedHandlers) {
      expect(registeredHandlers).toContain(handler)
    }
  })
})
