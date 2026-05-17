import { Database } from 'better-sqlite3'
import { DbConnection } from '@shared/types'
import { encryptCredential, decryptCredential } from '@main/security/keychain'
import { generateId } from '@main/utils/id'

export class DbConnectionRepository {
  private db: Database

  constructor(db: Database) {
    this.db = db
  }

  create(data: Omit<DbConnection, 'id'> & { password?: string }): DbConnection {
    const id = generateId()
    const passwordEncrypted = data.password
      ? encryptCredential(data.password)
      : null

    const stmt = this.db.prepare(`
      INSERT INTO DbConnection (id, name, db_type, host, port, database_name, username, password_encrypted, created_at, updated_at)
      VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
    `)
    stmt.run(
      id, data.name, data.dbType, data.host, data.port,
      data.databaseName, data.username, passwordEncrypted,
      Date.now(), Date.now()
    )

    return this.getById(id)!
  }

  getById(id: string): DbConnection | undefined {
    const stmt = this.db.prepare('SELECT * FROM DbConnection WHERE id = ?')
    const row = stmt.get(id) as Record<string, unknown> | undefined
    return row ? this.mapRow(row) : undefined
  }

  list(): DbConnection[] {
    const stmt = this.db.prepare('SELECT * FROM DbConnection ORDER BY created_at DESC')
    const rows = stmt.all() as Record<string, unknown>[]
    return rows.map(r => this.mapRow(r))
  }

  update(id: string, data: Partial<DbConnection> & { password?: string }): DbConnection {
    const sets: string[] = []
    const values: unknown[] = []

    if (data.name !== undefined) { sets.push('name = ?'); values.push(data.name) }
    if (data.dbType !== undefined) { sets.push('db_type = ?'); values.push(data.dbType) }
    if (data.host !== undefined) { sets.push('host = ?'); values.push(data.host) }
    if (data.port !== undefined) { sets.push('port = ?'); values.push(data.port) }
    if (data.databaseName !== undefined) { sets.push('database_name = ?'); values.push(data.databaseName) }
    if (data.username !== undefined) { sets.push('username = ?'); values.push(data.username) }
    if (data.password !== undefined) {
      sets.push('password_encrypted = ?')
      values.push(encryptCredential(data.password))
    }
    sets.push('updated_at = ?')
    values.push(Date.now())
    values.push(id)

    const stmt = this.db.prepare(`UPDATE DbConnection SET ${sets.join(', ')} WHERE id = ?`)
    stmt.run(...values)

    return this.getById(id)!
  }

  delete(id: string): void {
    const stmt = this.db.prepare('DELETE FROM DbConnection WHERE id = ?')
    stmt.run(id)
  }

  getPassword(id: string): string | null {
    const stmt = this.db.prepare('SELECT password_encrypted FROM DbConnection WHERE id = ?')
    const row = stmt.get(id) as { password_encrypted: Buffer } | undefined
    if (!row?.password_encrypted) return null
    return decryptCredential(row.password_encrypted)
  }

  private mapRow(row: Record<string, unknown>): DbConnection {
    return {
      id: row.id as string,
      name: row.name as string,
      dbType: row.db_type as DbConnection['dbType'],
      host: row.host as string,
      port: row.port as number,
      databaseName: row.database_name as string,
      username: row.username as string
    }
  }
}
