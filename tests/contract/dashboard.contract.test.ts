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
  }
}))

import { DA_DASHBOARD } from '../../src/main/ipc/channels'
import { registerDashboardHandlers } from '../../src/main/ipc/handlers/dashboard'

describe('da:dashboard IPC contract', () => {
  test('registers all required handlers', () => {
    const mockDashboardRepo = {
      create: vi.fn(),
      list: vi.fn(),
      getById: vi.fn(),
      rename: vi.fn(),
      updateLayout: vi.fn(),
      delete: vi.fn()
    }

    const mockWidgetRepo = {
      create: vi.fn(),
      getById: vi.fn(),
      listByDashboard: vi.fn(),
      update: vi.fn(),
      delete: vi.fn()
    }

    registerDashboardHandlers(mockDashboardRepo as any, mockWidgetRepo as any)

    const dashboardPrefix = `${DA_DASHBOARD}:`
    const expectedHandlers = [
      `${dashboardPrefix}listDashboards`,
      `${dashboardPrefix}createDashboard`,
      `${dashboardPrefix}renameDashboard`,
      `${dashboardPrefix}deleteDashboard`,
      `${dashboardPrefix}getDashboard`,
      `${dashboardPrefix}updateLayout`,
      `${dashboardPrefix}updateWidget`,
      `${dashboardPrefix}deleteWidget`,
      `${dashboardPrefix}toggleViewMode`,
    ]
    
    for (const handler of expectedHandlers) {
      expect(registeredHandlers).toContain(handler)
    }
  })
})
