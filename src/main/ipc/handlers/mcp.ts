import { ipcMain } from 'electron'
import { DA_MCP } from '../channels'
import { McpServerRepository } from '../../db/mcp-server'
import { mcpRegistry } from '../../mcp/registry'
import { McpServerConfig, McpServerState, McpServerStatus } from '@shared/types'

export function registerMcpHandlers(mcpRepo: McpServerRepository): void {
  ipcMain.handle(`${DA_MCP}:listServers`, async (): Promise<McpServerState[]> => {
    return mcpRepo.list()
  })

  ipcMain.handle(`${DA_MCP}:addServer`, async (_event, config: Omit<McpServerConfig, 'id'>): Promise<McpServerState> => {
    const server = mcpRepo.create(config)
    const result = await mcpRegistry.addServer(server)
    mcpRepo.updateStatus(server.id, result.status, result.lastError)
    return result
  })

  ipcMain.handle(`${DA_MCP}:updateServer`, async (_event, id: string, config: Partial<McpServerConfig>): Promise<McpServerState> => {
    const updated = mcpRepo.update(id, config)
    return mcpRegistry.updateServer(id, updated)
  })

  ipcMain.handle(`${DA_MCP}:deleteServer`, async (_event, id: string): Promise<void> => {
    await mcpRegistry.removeServer(id)
    mcpRepo.delete(id)
  })

  ipcMain.handle(`${DA_MCP}:listTools`, async (_event, serverId: string) => {
    return mcpRegistry.listTools(serverId)
  })

  ipcMain.handle(`${DA_MCP}:listResources`, async (_event, serverId: string) => {
    return mcpRegistry.listResources(serverId)
  })

  // Status change events
  mcpRegistry.on('statusChange', (serverId: string, status: McpServerStatus, error?: string) => {
    mcpRepo.updateStatus(serverId, status, error)
    // Broadcast to all renderer windows
    const { BrowserWindow } = require('electron')
    BrowserWindow.getAllWindows().forEach((win: Electron.BrowserWindow) => {
      win.webContents.send(`${DA_MCP}:onStatusChange`, serverId, status, error)
    })
  })
}
