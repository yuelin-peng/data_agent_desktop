import { createConnection as createTcpConnection } from 'net'
import Database from 'better-sqlite3'
import mysql from 'mysql2/promise'
import { Client as PgClient } from 'pg'
import { Connection as TediousConnection, Request as TediousRequest } from 'tedious'

export interface DbDriver {
  connect(config: { host: string; port: number; database: string; username: string; password: string }): Promise<unknown>
  execute(sql: string): Promise<{ columns: string[]; rows: unknown[][] }>
  test(): Promise<{ success: boolean; message: string; latencyMs: number }>
  getSchema(): Promise<{ tableName: string; columnName: string; dataType: string; comment?: string }[]>
  close(): Promise<void>
}

export function createDriver(dbType: string): DbDriver {
  switch (dbType) {
    case 'mysql':
      return new MySqlDriver()
    case 'postgres':
      return new PostgresDriver()
    case 'sqlserver':
      return new SqlServerDriver()
    case 'sqlite':
      return new SqliteDriver()
    default:
      throw new Error(`Unsupported database type: ${dbType}`)
  }
}

function friendlyErrorMessage(err: unknown): string {
  const msg = String(err)
  if (msg.includes('ECONNREFUSED') || msg.includes('ECONNREFUSED')) {
    return 'Connection refused. Please check that the database is running and the host/port are correct.'
  }
  if (msg.includes('ETIMEDOUT')) {
    return 'Connection timed out. Please check that the host and port are correct and the database is accessible.'
  }
  if (msg.includes('ENOTFOUND')) {
    return 'Host not found. Please check that the host address is correct.'
  }
  if (msg.includes('EHOSTUNREACH')) {
    return 'Host is unreachable. Please check your network connection.'
  }
  if (msg.includes('ECONNRESET')) {
    return 'Connection was reset. The database may have closed the connection.'
  }
  if (msg.includes('access denied') || msg.includes('Access denied') || msg.includes('authentication failed') || msg.includes('Authentication failed')) {
    return 'Authentication failed. Please check your username and password.'
  }
  if (msg.includes('unknown database') || msg.includes('does not exist')) {
    return 'Database not found. Please check the database name.'
  }
  return `Connection failed: ${msg}`
}

class MySqlDriver implements DbDriver {
  private client: mysql.Connection | null = null

  async connect(config: { host: string; port: number; database: string; username: string; password: string }): Promise<unknown> {
    this.client = await mysql.createConnection({
      host: config.host,
      port: config.port,
      database: config.database,
      user: config.username,
      password: config.password,
      connectTimeout: 10000
    })
    return this.client
  }

  async execute(sql: string): Promise<{ columns: string[]; rows: unknown[][] }> {
    if (!this.client) throw new Error('Not connected')
    const [rows] = await this.client.execute(sql)
    if (!Array.isArray(rows)) return { columns: [], rows: [] }
    const cols = rows.length > 0 ? Object.keys(rows[0] as object) : []
    const data = rows.map(r => cols.map(c => (r as Record<string, unknown>)[c]))
    return { columns: cols, rows: data }
  }

  async test(): Promise<{ success: boolean; message: string; latencyMs: number }> {
    const start = Date.now()
    if (!this.client) {
      return { success: false, message: 'Not connected', latencyMs: 0 }
    }
    try {
      await this.client.execute('SELECT 1')
      return { success: true, message: 'Connected', latencyMs: Date.now() - start }
    } catch (err) {
      return { success: false, message: friendlyErrorMessage(err), latencyMs: Date.now() - start }
    }
  }

  async getSchema(): Promise<{ tableName: string; columnName: string; dataType: string; comment?: string }[]> {
    if (!this.client) return []
    const [rows] = await this.client.execute(`
      SELECT table_name, column_name, data_type, column_comment
      FROM information_schema.columns
      WHERE table_schema = DATABASE()
      ORDER BY table_name, ordinal_position
    `)
    if (!Array.isArray(rows)) return []
    return rows.map(r => ({
      tableName: (r as Record<string, unknown>).TABLE_NAME as string,
      columnName: (r as Record<string, unknown>).COLUMN_NAME as string,
      dataType: (r as Record<string, unknown>).DATA_TYPE as string,
      comment: ((r as Record<string, unknown>).COLUMN_COMMENT as string) || undefined
    }))
  }

  async close(): Promise<void> {
    if (this.client) {
      await this.client.end()
      this.client = null
    }
  }
}

class PostgresDriver implements DbDriver {
  private client: PgClient | null = null

  async connect(config: { host: string; port: number; database: string; username: string; password: string }): Promise<unknown> {
    this.client = new PgClient({
      host: config.host,
      port: config.port,
      database: config.database,
      user: config.username,
      password: config.password,
      connectionTimeoutMillis: 10000
    })
    await this.client.connect()
    return this.client
  }

  async execute(sql: string): Promise<{ columns: string[]; rows: unknown[][] }> {
    if (!this.client) throw new Error('Not connected')
    const res = await this.client.query(sql)
    const cols = res.fields.map(f => f.name)
    const data = res.rows.map(r => cols.map(c => r[c]))
    return { columns: cols, rows: data }
  }

  async test(): Promise<{ success: boolean; message: string; latencyMs: number }> {
    const start = Date.now()
    if (!this.client) {
      return { success: false, message: 'Not connected', latencyMs: 0 }
    }
    try {
      await this.client.query('SELECT 1')
      return { success: true, message: 'Connected', latencyMs: Date.now() - start }
    } catch (err) {
      return { success: false, message: friendlyErrorMessage(err), latencyMs: Date.now() - start }
    }
  }

  async getSchema(): Promise<{ tableName: string; columnName: string; dataType: string; comment?: string }[]> {
    if (!this.client) return []
    const res = await this.client.query(`
      SELECT table_name, column_name, data_type, col_description(pgc.oid, a.attnum) as comment
      FROM information_schema.columns c
      JOIN pg_class pgc ON pgc.relname = c.table_name
      JOIN pg_attribute a ON a.attrelid = pgc.oid AND a.attname = c.column_name
      WHERE c.table_schema = 'public'
      ORDER BY c.table_name, c.ordinal_position
    `)
    return res.rows.map(r => ({
      tableName: r.table_name as string,
      columnName: r.column_name as string,
      dataType: r.data_type as string,
      comment: (r.comment as string) || undefined
    }))
  }

  async close(): Promise<void> {
    if (this.client) {
      await this.client.end()
      this.client = null
    }
  }
}

class SqlServerDriver implements DbDriver {
  private connection: TediousConnection | null = null

  async connect(config: { host: string; port: number; database: string; username: string; password: string }): Promise<unknown> {
    return new Promise((resolve, reject) => {
      this.connection = new TediousConnection({
        server: config.host,
        options: {
          port: config.port,
          database: config.database,
          trustServerCertificate: true,
          connectTimeout: 10000
        },
        authentication: {
          type: 'default',
          options: {
            userName: config.username,
            password: config.password
          }
        }
      })
      this.connection.on('connect', () => resolve(this.connection))
      this.connection.on('errorMessage', (err) => reject(new Error(err.message)))
      this.connection.on('error', (err) => reject(err))
      this.connection.connect()
    })
  }

  async execute(sql: string): Promise<{ columns: string[]; rows: unknown[][] }> {
    if (!this.connection) throw new Error('Not connected')
    return new Promise((resolve, reject) => {
      const rows: unknown[][] = []
      let columns: string[] = []
      const request = new TediousRequest(sql, (err) => {
        if (err) reject(err)
        else resolve({ columns, rows })
      })
      request.on('columnMetadata', (metadata) => {
        columns = metadata.map(m => m.colName)
      })
      request.on('row', (cols) => {
        rows.push(cols.map(c => c.value))
      })
      this.connection!.execSql(request)
    })
  }

  async test(): Promise<{ success: boolean; message: string; latencyMs: number }> {
    const start = Date.now()
    if (!this.connection) {
      return { success: false, message: 'Not connected', latencyMs: 0 }
    }
    try {
      await new Promise<void>((resolve, reject) => {
        const request = new TediousRequest('SELECT 1', (err) => {
          if (err) reject(err)
          else resolve()
        })
        this.connection!.execSql(request)
      })
      return { success: true, message: 'Connected', latencyMs: Date.now() - start }
    } catch (err) {
      return { success: false, message: friendlyErrorMessage(err), latencyMs: Date.now() - start }
    }
  }

  async getSchema(): Promise<{ tableName: string; columnName: string; dataType: string; comment?: string }[]> {
    if (!this.connection) return []
    return new Promise((resolve, reject) => {
      const result: { tableName: string; columnName: string; dataType: string; comment?: string }[] = []
      const request = new TediousRequest(`
        SELECT TABLE_NAME, COLUMN_NAME, DATA_TYPE
        FROM INFORMATION_SCHEMA.COLUMNS
        ORDER BY TABLE_NAME, ORDINAL_POSITION
      `, (err) => {
        if (err) reject(err)
        else resolve(result)
      })
      request.on('row', (cols) => {
        result.push({
          tableName: cols[0].value as string,
          columnName: cols[1].value as string,
          dataType: cols[2].value as string
        })
      })
      this.connection!.execSql(request)
    })
  }

  async close(): Promise<void> {
    if (this.connection) {
      this.connection.close()
      this.connection = null
    }
  }
}

class SqliteDriver implements DbDriver {
  private db: Database.Database | null = null

  async connect(config: { host: string; port: number; database: string; username: string; password: string }): Promise<unknown> {
    this.db = new Database(config.database)
    return this.db
  }

  async execute(sql: string): Promise<{ columns: string[]; rows: unknown[][] }> {
    if (!this.db) throw new Error('Not connected')
    const stmt = this.db.prepare(sql)
    const rows = stmt.all() as Record<string, unknown>[]
    const cols = rows.length > 0 ? Object.keys(rows[0]) : []
    const data = rows.map(r => cols.map(c => r[c]))
    return { columns: cols, rows: data }
  }

  async test(): Promise<{ success: boolean; message: string; latencyMs: number }> {
    const start = Date.now()
    if (!this.db) {
      return { success: false, message: 'Not connected', latencyMs: 0 }
    }
    try {
      this.db.prepare('SELECT 1').get()
      return { success: true, message: 'Connected', latencyMs: Date.now() - start }
    } catch (err) {
      return { success: false, message: friendlyErrorMessage(err), latencyMs: Date.now() - start }
    }
  }

  async getSchema(): Promise<{ tableName: string; columnName: string; dataType: string; comment?: string }[]> {
    if (!this.db) return []
    const rows = this.db.prepare(`
      SELECT m.name as table_name, p.name as column_name, p.type as data_type
      FROM sqlite_master m
      JOIN pragma_table_info(m.name) p
      WHERE m.type = 'table'
      ORDER BY m.name, p.cid
    `).all() as Record<string, unknown>[]
    return rows.map(r => ({
      tableName: r.table_name as string,
      columnName: r.column_name as string,
      dataType: r.data_type as string
    }))
  }

  async close(): Promise<void> {
    if (this.db) {
      this.db.close()
      this.db = null
    }
  }
}
