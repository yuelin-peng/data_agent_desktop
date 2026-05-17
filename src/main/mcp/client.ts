import { McpTool, McpResource, McpServerConfig } from '@shared/types'
import { McpTransport, StdioTransport, SseTransport } from './transport'

export class McpClient {
  private transport: McpTransport | null = null
  private tools: McpTool[] = []
  private resources: McpResource[] = []

  constructor(private config: McpServerConfig) {}

  async connect(): Promise<void> {
    if (this.config.transportType === 'stdio') {
      this.transport = new StdioTransport(
        this.config.command || '',
        this.config.args || [],
        this.config.env || {}
      )
    } else {
      this.transport = new SseTransport(this.config.sseUrl || '')
    }

    await this.transport.connect()

    // Initialize MCP protocol
    await this.transport.send({
      jsonrpc: '2.0',
      id: 1,
      method: 'initialize',
      params: {
        protocolVersion: '2024-11-05',
        capabilities: {},
        clientInfo: { name: 'nextgen-text2sql', version: '2.0.0' }
      }
    })

    // List tools and resources
    await this.listTools()
    await this.listResources()
  }

  async disconnect(): Promise<void> {
    await this.transport?.disconnect()
    this.transport = null
    this.tools = []
    this.resources = []
  }

  async listTools(): Promise<McpTool[]> {
    // Placeholder: would send tools/list request and parse response
    this.tools = []
    return this.tools
  }

  async listResources(): Promise<McpResource[]> {
    // Placeholder: would send resources/list request and parse response
    this.resources = []
    return this.resources
  }

  async callTool(name: string, args: object): Promise<unknown> {
    if (!this.transport) throw new Error('Not connected')
    await this.transport.send({
      jsonrpc: '2.0',
      id: Date.now(),
      method: 'tools/call',
      params: { name, arguments: args }
    })
    return null
  }

  isConnected(): boolean {
    return this.transport?.isConnected() || false
  }

  getConfig(): McpServerConfig {
    return this.config
  }
}
