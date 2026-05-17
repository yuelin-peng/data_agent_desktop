import { ipcMain } from 'electron'
import { DA_APP } from '../channels'
import { AuditLogger } from '../../security/audit-log'
import { app } from 'electron'

export function registerAppHandlers(auditLogger: AuditLogger): void {
  ipcMain.handle(`${DA_APP}:getState`, async () => ({
    version: app.getVersion(),
    theme: 'light' as const
  }))

  ipcMain.handle(`${DA_APP}:onError`, async (_event, error: unknown) => {
    console.error('Renderer error:', error)
  })

  ipcMain.handle(`${DA_APP}:getAuditLogs`, async (_event, limit?: number) => {
    return auditLogger.getRecent(limit || 100)
  })

  ipcMain.handle(`${DA_APP}:exportDashboard`, async (_event, dashboardId: string): Promise<string> => {
    // Placeholder: would serialize dashboard + widgets + query metadata
    return JSON.stringify({ dashboardId, exportedAt: Date.now() })
  })

  ipcMain.handle(`${DA_APP}:importDashboard`, async (_event, json: string) => {
    const data = JSON.parse(json)
    // Placeholder: would create dashboard from imported data
    return data
  })
}
