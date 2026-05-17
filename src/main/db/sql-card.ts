import { Database } from 'better-sqlite3'
import { SqlCard } from '@shared/types'
import { generateId } from '@main/utils/id'

export class SqlCardRepository {
  private db: Database

  constructor(db: Database) {
    this.db = db
  }

  create(data: Omit<SqlCard, 'id'>): SqlCard {
    const id = generateId()

    const stmt = this.db.prepare(`
      INSERT INTO SqlCard (id, sql, title, explanation, execution_status, execution_time_ms, row_count, created_at)
      VALUES (?, ?, ?, ?, ?, ?, ?, ?)
    `)
    stmt.run(
      id, data.sql, data.title, data.explanation || null,
      data.executionStatus, data.executionTimeMs || null,
      data.rowCount || null, Date.now()
    )

    return { ...data, id }
  }

  getById(id: string): SqlCard | undefined {
    const stmt = this.db.prepare('SELECT * FROM SqlCard WHERE id = ?')
    const row = stmt.get(id) as Record<string, unknown> | undefined
    return row ? this.mapRow(row) : undefined
  }

  update(id: string, data: Partial<SqlCard>): SqlCard {
    const sets: string[] = []
    const values: unknown[] = []

    if (data.sql !== undefined) { sets.push('sql = ?'); values.push(data.sql) }
    if (data.title !== undefined) { sets.push('title = ?'); values.push(data.title) }
    if (data.explanation !== undefined) { sets.push('explanation = ?'); values.push(data.explanation) }
    if (data.executionStatus !== undefined) { sets.push('execution_status = ?'); values.push(data.executionStatus) }
    if (data.executionTimeMs !== undefined) { sets.push('execution_time_ms = ?'); values.push(data.executionTimeMs) }
    if (data.rowCount !== undefined) { sets.push('row_count = ?'); values.push(data.rowCount) }
    if (data.pinnedToDashboardId !== undefined) { sets.push('pinned_to_dashboard_id = ?'); values.push(data.pinnedToDashboardId) }
    values.push(id)

    const stmt = this.db.prepare(`UPDATE SqlCard SET ${sets.join(', ')} WHERE id = ?`)
    stmt.run(...values)

    return this.getById(id)!
  }

  pinToDashboard(id: string, dashboardId: string): void {
    this.db.prepare('UPDATE SqlCard SET pinned_to_dashboard_id = ? WHERE id = ?').run(dashboardId, id)
  }

  private mapRow(row: Record<string, unknown>): SqlCard {
    return {
      id: row.id as string,
      sql: row.sql as string,
      title: row.title as string,
      explanation: row.explanation as string | undefined,
      executionStatus: row.execution_status as SqlCard['executionStatus'],
      executionTimeMs: row.execution_time_ms as number | undefined,
      rowCount: row.row_count as number | undefined,
      pinnedToDashboardId: row.pinned_to_dashboard_id as string | undefined
    }
  }
}
