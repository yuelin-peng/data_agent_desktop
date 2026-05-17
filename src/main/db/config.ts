import { Database } from 'better-sqlite3'

export class ConfigStore {
  private db: Database

  constructor(db: Database) {
    this.db = db
  }

  get<T>(key: string, defaultValue?: T): T | undefined {
    const stmt = this.db.prepare('SELECT value FROM AppConfig WHERE key = ?')
    const row = stmt.get(key) as { value: string } | undefined
    if (!row) return defaultValue
    try {
      return JSON.parse(row.value) as T
    } catch {
      return row.value as unknown as T
    }
  }

  set<T>(key: string, value: T): void {
    const stmt = this.db.prepare(
      'INSERT OR REPLACE INTO AppConfig (key, value, updated_at) VALUES (?, ?, ?)'
    )
    stmt.run(key, JSON.stringify(value), Date.now())
  }

  delete(key: string): void {
    const stmt = this.db.prepare('DELETE FROM AppConfig WHERE key = ?')
    stmt.run(key)
  }

  getAll(): Record<string, unknown> {
    const stmt = this.db.prepare('SELECT key, value FROM AppConfig')
    const rows = stmt.all() as { key: string; value: string }[]
    const result: Record<string, unknown> = {}
    for (const row of rows) {
      try {
        result[row.key] = JSON.parse(row.value)
      } catch {
        result[row.key] = row.value
      }
    }
    return result
  }
}
