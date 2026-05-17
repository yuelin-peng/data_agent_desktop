import { contextBridge, ipcRenderer } from 'electron'
import {
  DA_LLM,
  DA_MCP,
  DA_CHAT,
  DA_DASHBOARD,
  DA_DB,
  DA_SHARE,
  DA_APP
} from '../main/ipc/channels'

const windowApi = {
  minimize: () => ipcRenderer.invoke('da:app:minimizeWindow'),
  maximize: () => ipcRenderer.invoke('da:app:maximizeWindow'),
  close: () => ipcRenderer.invoke('da:app:closeWindow'),
  isMaximized: () => ipcRenderer.invoke('da:app:isMaximized'),
  onMaximizeChange: (callback: (maximized: boolean) => void) => {
    const handler = (_: unknown, maximized: boolean) => callback(maximized)
    ipcRenderer.on('window:maximize-change', handler)
    return () => ipcRenderer.removeListener('window:maximize-change', handler)
  }
}

const appEvents = {
  onNewChat: (callback: () => void) => {
    const handler = () => callback()
    ipcRenderer.on('app:new-chat', handler)
    return () => ipcRenderer.removeListener('app:new-chat', handler)
  },
  onNewDashboard: (callback: () => void) => {
    const handler = () => callback()
    ipcRenderer.on('app:new-dashboard', handler)
    return () => ipcRenderer.removeListener('app:new-dashboard', handler)
  }
}

contextBridge.exposeInMainWorld('electron', {
  db: {
    listConnections: () => ipcRenderer.invoke(`${DA_DB}:listConnections`),
    createConnection: (config: unknown, password: string) =>
      ipcRenderer.invoke(`${DA_DB}:createConnection`, config, password),
    updateConnection: (id: string, config: unknown, password?: string) =>
      ipcRenderer.invoke(`${DA_DB}:updateConnection`, id, config, password),
    deleteConnection: (id: string) => ipcRenderer.invoke(`${DA_DB}:deleteConnection`, id),
    testConnection: (id: string) => ipcRenderer.invoke(`${DA_DB}:testConnection`, id),
    testConnectionConfig: (config: unknown, password: string) =>
      ipcRenderer.invoke(`${DA_DB}:testConnectionConfig`, config, password),
    getSchema: (connectionId: string) => ipcRenderer.invoke(`${DA_DB}:getSchema`, connectionId),
    refreshSchema: (connectionId: string) => ipcRenderer.invoke(`${DA_DB}:refreshSchema`, connectionId)
  },
  llm: {
    listProviders: () => ipcRenderer.invoke(`${DA_LLM}:listProviders`),
    createProvider: (config: unknown, apiKey: string) =>
      ipcRenderer.invoke(`${DA_LLM}:createProvider`, config, apiKey),
    updateProvider: (id: string, config: unknown, apiKey?: string) =>
      ipcRenderer.invoke(`${DA_LLM}:updateProvider`, id, config, apiKey),
    deleteProvider: (id: string) => ipcRenderer.invoke(`${DA_LLM}:deleteProvider`, id),
    setDefaultProvider: (id: string) => ipcRenderer.invoke(`${DA_LLM}:setDefaultProvider`, id),
    generateStream: (request: unknown) => ipcRenderer.invoke(`${DA_LLM}:generateStream`, request),
    onStreamChunk: (_callback: unknown) => {
      // Not currently used; return no-op unsubscribe
      return () => {}
    }
  },
  mcp: {
    listServers: () => ipcRenderer.invoke(`${DA_MCP}:listServers`),
    addServer: (config: unknown) => ipcRenderer.invoke(`${DA_MCP}:addServer`, config),
    updateServer: (id: string, config: unknown) => ipcRenderer.invoke(`${DA_MCP}:updateServer`, id, config),
    deleteServer: (id: string) => ipcRenderer.invoke(`${DA_MCP}:deleteServer`, id),
    listTools: (serverId: string) => ipcRenderer.invoke(`${DA_MCP}:listTools`, serverId),
    listResources: (serverId: string) => ipcRenderer.invoke(`${DA_MCP}:listResources`, serverId),
    onStatusChange: (callback: (serverId: string, status: string, error?: string) => void) => {
      const handler = (_: unknown, serverId: string, status: string, error?: string) =>
        callback(serverId, status, error)
      ipcRenderer.on(`${DA_MCP}:onStatusChange`, handler)
      return () => ipcRenderer.removeListener(`${DA_MCP}:onStatusChange`, handler)
    }
  },
  chat: {
    createSession: (connectionId: string, providerId: string) =>
      ipcRenderer.invoke(`${DA_CHAT}:createSession`, connectionId, providerId),
    listSessions: (limit?: number) => ipcRenderer.invoke(`${DA_CHAT}:listSessions`, limit),
    getSession: (sessionId: string) => ipcRenderer.invoke(`${DA_CHAT}:getSession`, sessionId),
    deleteSession: (sessionId: string) => ipcRenderer.invoke(`${DA_CHAT}:deleteSession`, sessionId),
    renameSession: (sessionId: string, title: string) => ipcRenderer.invoke(`${DA_CHAT}:renameSession`, sessionId, title),
    sendMessage: (request: unknown) => ipcRenderer.invoke(`${DA_CHAT}:sendMessage`, request),
    executeSql: (sqlCardId: string) => ipcRenderer.invoke(`${DA_CHAT}:executeSql`, sqlCardId),
    editSql: (sqlCardId: string, newSql: string) => ipcRenderer.invoke(`${DA_CHAT}:editSql`, sqlCardId, newSql),
    pinToDashboard: (sqlCardId: string, dashboardId?: string) =>
      ipcRenderer.invoke(`${DA_CHAT}:pinToDashboard`, sqlCardId, dashboardId),
    onMessage: (callback: (message: unknown) => void) => {
      const handler = (_: unknown, message: unknown) => callback(message)
      ipcRenderer.on(`${DA_CHAT}:onMessage`, handler)
      return () => ipcRenderer.removeListener(`${DA_CHAT}:onMessage`, handler)
    },
    onSqlCard: (callback: (sqlCard: unknown) => void) => {
      const handler = (_: unknown, sqlCard: unknown) => callback(sqlCard)
      ipcRenderer.on(`${DA_CHAT}:onSqlCard`, handler)
      return () => ipcRenderer.removeListener(`${DA_CHAT}:onSqlCard`, handler)
    }
  },
  dashboard: {
    listDashboards: () => ipcRenderer.invoke(`${DA_DASHBOARD}:listDashboards`),
    createDashboard: (name: string, description?: string) =>
      ipcRenderer.invoke(`${DA_DASHBOARD}:createDashboard`, name, description),
    renameDashboard: (id: string, name: string) =>
      ipcRenderer.invoke(`${DA_DASHBOARD}:renameDashboard`, id, name),
    deleteDashboard: (id: string) => ipcRenderer.invoke(`${DA_DASHBOARD}:deleteDashboard`, id),
    getDashboard: (id: string) => ipcRenderer.invoke(`${DA_DASHBOARD}:getDashboard`, id),
    updateLayout: (dashboardId: string, layout: unknown) =>
      ipcRenderer.invoke(`${DA_DASHBOARD}:updateLayout`, dashboardId, layout),
    updateWidget: (widget: unknown) => ipcRenderer.invoke(`${DA_DASHBOARD}:updateWidget`, widget),
    deleteWidget: (widgetId: string) => ipcRenderer.invoke(`${DA_DASHBOARD}:deleteWidget`, widgetId),
    toggleViewMode: (widgetId: string, viewMode: string) =>
      ipcRenderer.invoke(`${DA_DASHBOARD}:toggleViewMode`, widgetId, viewMode)
  },
  share: {
    captureImage: (request: unknown) => ipcRenderer.invoke(`${DA_SHARE}:captureImage`, request),
    saveToFile: (blob: Uint8Array, format: 'png' | 'jpeg') =>
      ipcRenderer.invoke(`${DA_SHARE}:saveToFile`, blob, format),
    copyToClipboard: (blob: Uint8Array) => ipcRenderer.invoke(`${DA_SHARE}:copyToClipboard`, blob)
  },
  app: {
    getState: () => ipcRenderer.invoke(`${DA_APP}:getState`),
    getAuditLogs: (limit?: number) => ipcRenderer.invoke(`${DA_APP}:getAuditLogs`, limit),
    exportDashboard: (dashboardId: string) => ipcRenderer.invoke(`${DA_APP}:exportDashboard`, dashboardId),
    importDashboard: (json: string) => ipcRenderer.invoke(`${DA_APP}:importDashboard`, json),
    onThemeChange: (_callback: unknown) => {
      // Not currently used; return no-op unsubscribe
      return () => {}
    },
    onError: (_callback: unknown) => {
      // Not currently used; return no-op unsubscribe
      return () => {}
    }
  },
  window: windowApi,
  events: appEvents
})
