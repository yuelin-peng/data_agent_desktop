import { Database } from 'better-sqlite3'
import { generateId } from '@main/utils/id'

export interface AuditEvent {
  sqlCardId: string
  eventType: 'sql_generated' | 'safety_passed' | 'safety_blocked' | 'executed' | 'error'
  details: Record<string, unknown>
}

export class AuditLogger {
  private db: Database

  constructor(db: Database) {
    this.db = db
  }

  logEvent(event: AuditEvent): void {
    const stmt = this.db.prepare(`
      INSERT INTO AuditLog (id, sql_card_id, event_type, details_json, created_at)
      VALUES (?, ?, ?, ?, ?)
    `)
    stmt.run(
      generateId(),
      event.sqlCardId,
      event.eventType,
      JSON.stringify(event.details),
      Date.now()
    )
  }

  getRecent(limit: number = 100): Array<{
    id: string
    sqlCardId: string
    eventType: string
    details: Record<string, unknown>
    createdAt: number
  }> {
    const stmt = this.db.prepare(
      'SELECT * FROM AuditLog ORDER BY created_at DESC LIMIT ?'
    )
    const rows = stmt.all(limit) as Array<{
      id: string
      sql_card_id: string
      event_type: string
      details_json: string
      created_at: number
    }>
    return rows.map(r => ({
      id: r.id,
      sqlCardId: r.sql_card_id,
      eventType: r.event_type,
      details: JSON.parse(r.details_json),
      createdAt: r.created_at
    }))
  }
}
