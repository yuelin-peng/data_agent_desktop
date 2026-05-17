import { Database } from 'better-sqlite3'
import { QueryResult } from '@shared/types'
import { generateId } from '@main/utils/id'

export class QueryResultRepository {
  private db: Database

  constructor(db: Database) {
    this.db = db
  }

  create(sqlCardId: string, result: QueryResult): void {
    const stmt = this.db.prepare(`
      INSERT INTO QueryResult (id, sql_card_id, columns, rows, created_at)
      VALUES (?, ?, ?, ?, ?)
    `)
    stmt.run(
      generateId(),
      sqlCardId,
      JSON.stringify(result.columns),
      JSON.stringify(result.rows.slice(0, 100)),
      Date.now()
    )
  }

  getBySqlCardId(sqlCardId: string): QueryResult | undefined {
    const stmt = this.db.prepare('SELECT * FROM QueryResult WHERE sql_card_id = ? ORDER BY created_at DESC LIMIT 1')
    const row = stmt.get(sqlCardId) as { columns: string; rows: string } | undefined
    if (!row) return undefined
    return {
      columns: JSON.parse(row.columns),
      rows: JSON.parse(row.rows)
    }
  }
}
