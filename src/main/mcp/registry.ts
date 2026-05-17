import { McpServerConfig, McpServerState, McpServerStatus, McpTool, McpResource } from '@shared/types'
import { McpClient } from './client'
import { EventEmitter } from 'events'

export class McpRegistry extends EventEmitter {
  private clients: Map<string, McpClient> = new Map()
  private retryAttempts: Map<string, number> = new Map()
  private readonly maxRetries = 3
  private readonly retryDelays = [1000, 2000, 4000]

  async addServer(config: McpServerConfig): Promise<McpServerState> {
    const client = new McpClient(config)
    this.clients.set(config.id, client)
    this.retryAttempts.set(config.id, 0)

    try {
      await client.connect()
      this.emit('statusChange', config.id, 'connected' as McpServerStatus)
      return {
        ...config,
        status: 'connected',
        lastError: undefined
      }
    } catch (err) {
      const errorMsg = String(err)
      this.emit('statusChange', config.id, 'error' as McpServerStatus, errorMsg)
      this.scheduleRetry(config.id)
      return {
        ...config,
        status: 'error',
        lastError: errorMsg
      }
    }
  }

  async removeServer(id: string): Promise<void> {
    const client = this.clients.get(id)
    if (client) {
      await client.disconnect()
      this.clients.delete(id)
      this.retryAttempts.delete(id)
    }
  }

  async updateServer(id: string, config: Partial<McpServerConfig>): Promise<McpServerState> {
    await this.removeServer(id)
    const updatedConfig = { ...this.getServerConfig(id), ...config, id }
    return this.addServer(updatedConfig as McpServerConfig)
  }

  getServerConfig(id: string): McpServerConfig {
    const client = this.clients.get(id)
    if (!client) throw new Error(`Server ${id} not found`)
    return client.getConfig()
  }

  isConnected(id: string): boolean {
    return this.clients.get(id)?.isConnected() || false
  }

  async listTools(id: string): Promise<McpTool[]> {
    const client = this.clients.get(id)
    if (!client) throw new Error(`Server ${id} not found`)
    return client.listTools()
  }

  async listResources(id: string): Promise<McpResource[]> {
    const client = this.clients.get(id)
    if (!client) throw new Error(`Server ${id} not found`)
    return client.listResources()
  }

  private scheduleRetry(id: string): void {
    const attempts = this.retryAttempts.get(id) || 0
    if (attempts >= this.maxRetries) return

    const delay = this.retryDelays[attempts] || 4000
    this.retryAttempts.set(id, attempts + 1)

    setTimeout(async () => {
      const client = this.clients.get(id)
      if (!client) return

      try {
        await client.connect()
        this.retryAttempts.set(id, 0)
        this.emit('statusChange', id, 'connected' as McpServerStatus)
      } catch (err) {
        this.emit('statusChange', id, 'error' as McpServerStatus, String(err))
        this.scheduleRetry(id)
      }
    }, delay)
  }

  async reconnectAll(): Promise<void> {
    for (const [id, client] of this.clients) {
      if (!client.isConnected()) {
        try {
          await client.connect()
          this.emit('statusChange', id, 'connected' as McpServerStatus)
        } catch (err) {
          this.emit('statusChange', id, 'error' as McpServerStatus, String(err))
        }
      }
    }
  }
}

export const mcpRegistry = new McpRegistry()
