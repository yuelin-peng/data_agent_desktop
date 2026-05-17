import { Database } from 'better-sqlite3'
import { McpServerConfig, McpServerState } from '@shared/types'
import { generateId } from '@main/utils/id'

export class McpServerRepository {
  private db: Database

  constructor(db: Database) {
    this.db = db
  }

  create(data: Omit<McpServerConfig, 'id'>): McpServerState {
    const id = generateId()

    const stmt = this.db.prepare(`
      INSERT INTO McpServer (id, name, transport_type, command, args, env, sse_url, status, created_at)
      VALUES (?, ?, ?, ?, ?, ?, ?, 'disconnected', ?)
    `)
    stmt.run(
      id, data.name, data.transportType,
      data.command || null,
      data.args ? JSON.stringify(data.args) : null,
      data.env ? JSON.stringify(data.env) : null,
      data.sseUrl || null,
      Date.now()
    )

    return this.getById(id)!
  }

  getById(id: string): McpServerState | undefined {
    const stmt = this.db.prepare('SELECT * FROM McpServer WHERE id = ?')
    const row = stmt.get(id) as Record<string, unknown> | undefined
    return row ? this.mapRow(row) : undefined
  }

  list(): McpServerState[] {
    const stmt = this.db.prepare('SELECT * FROM McpServer ORDER BY created_at DESC')
    const rows = stmt.all() as Record<string, unknown>[]
    return rows.map(r => this.mapRow(r))
  }

  update(id: string, data: Partial<McpServerConfig>): McpServerState {
    const sets: string[] = []
    const values: unknown[] = []

    if (data.name !== undefined) { sets.push('name = ?'); values.push(data.name) }
    if (data.transportType !== undefined) { sets.push('transport_type = ?'); values.push(data.transportType) }
    if (data.command !== undefined) { sets.push('command = ?'); values.push(data.command) }
    if (data.args !== undefined) { sets.push('args = ?'); values.push(JSON.stringify(data.args)) }
    if (data.env !== undefined) { sets.push('env = ?'); values.push(JSON.stringify(data.env)) }
    if (data.sseUrl !== undefined) { sets.push('sse_url = ?'); values.push(data.sseUrl) }
    values.push(id)

    const stmt = this.db.prepare(`UPDATE McpServer SET ${sets.join(', ')} WHERE id = ?`)
    stmt.run(...values)

    return this.getById(id)!
  }

  updateStatus(id: string, status: McpServerState['status'], lastError?: string): void {
    this.db.prepare('UPDATE McpServer SET status = ?, last_error = ? WHERE id = ?')
      .run(status, lastError || null, id)
  }

  delete(id: string): void {
    this.db.prepare('DELETE FROM McpServer WHERE id = ?').run(id)
  }

  private mapRow(row: Record<string, unknown>): McpServerState {
    return {
      id: row.id as string,
      name: row.name as string,
      transportType: row.transport_type as McpServerConfig['transportType'],
      command: row.command as string | undefined,
      args: row.args ? JSON.parse(row.args as string) : undefined,
      env: row.env ? JSON.parse(row.env as string) : undefined,
      sseUrl: row.sse_url as string | undefined,
      status: row.status as McpServerState['status'],
      lastError: row.last_error as string | undefined
    }
  }
}
