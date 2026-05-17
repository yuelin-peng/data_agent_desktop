import { ChildProcess, spawn } from 'child_process'
import * as EventSource from 'eventsource'

export interface McpTransport {
  connect(): Promise<void>
  disconnect(): Promise<void>
  send(message: unknown): Promise<void>
  onMessage(callback: (message: unknown) => void): void
  isConnected(): boolean
}

export class StdioTransport implements McpTransport {
  private process: ChildProcess | null = null
  private onMessageCallback: ((message: unknown) => void) | null = null
  private connected = false

  constructor(
    private command: string,
    private args: string[] = [],
    private env: Record<string, string> = {}
  ) {}

  async connect(): Promise<void> {
    return new Promise((resolve, reject) => {
      try {
        this.process = spawn(this.command, this.args, {
          env: { ...process.env, ...this.env },
          stdio: ['pipe', 'pipe', 'pipe']
        })

        this.process.stdout?.on('data', (data: Buffer) => {
          try {
            const message = JSON.parse(data.toString())
            this.onMessageCallback?.(message)
          } catch {
            // Ignore non-JSON output
          }
        })

        this.process.stderr?.on('data', (data: Buffer) => {
          console.error('MCP stderr:', data.toString())
        })

        this.process.on('error', (err) => {
          this.connected = false
          reject(err)
        })

        this.process.on('exit', () => {
          this.connected = false
        })

        // Give it a moment to start
        setTimeout(() => {
          this.connected = true
          resolve()
        }, 500)
      } catch (err) {
        reject(err)
      }
    })
  }

  async disconnect(): Promise<void> {
    if (this.process) {
      this.process.kill()
      this.process = null
    }
    this.connected = false
  }

  async send(message: unknown): Promise<void> {
    if (!this.process?.stdin?.writable) {
      throw new Error('Transport not connected')
    }
    this.process.stdin.write(JSON.stringify(message) + '\n')
  }

  onMessage(callback: (message: unknown) => void): void {
    this.onMessageCallback = callback
  }

  isConnected(): boolean {
    return this.connected && this.process !== null && !this.process.killed
  }
}

export class SseTransport implements McpTransport {
  private eventSource: EventSource | null = null
  private onMessageCallback: ((message: unknown) => void) | null = null
  private connected = false

  constructor(private url: string) {}

  async connect(): Promise<void> {
    return new Promise((resolve, reject) => {
      try {
        const EventSourceConstructor = (EventSource as unknown as { new(url: string): EventSource })
        this.eventSource = new EventSourceConstructor(this.url)

        if (this.eventSource) {
          this.eventSource.onopen = () => {
            this.connected = true
            resolve()
          }

          this.eventSource.onmessage = (event: MessageEvent) => {
            try {
              const message = JSON.parse(event.data)
              this.onMessageCallback?.(message)
            } catch {
              // Ignore non-JSON messages
            }
          }

          this.eventSource.onerror = (err: Event) => {
            this.connected = false
            reject(err)
          }
        }
      } catch (err) {
        reject(err)
      }
    })
  }

  async disconnect(): Promise<void> {
    this.eventSource?.close()
    this.eventSource = null
    this.connected = false
  }

  async send(_message: unknown): Promise<void> {
    // SSE is typically server-to-client only
    // For bidirectional, you'd need a separate POST endpoint
    throw new Error('SSE transport does not support client-to-server messages')
  }

  onMessage(callback: (message: unknown) => void): void {
    this.onMessageCallback = callback
  }

  isConnected(): boolean {
    return this.connected && this.eventSource?.readyState === 1
  }
}
