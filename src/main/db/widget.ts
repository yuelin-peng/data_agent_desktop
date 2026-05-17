import { Database } from 'better-sqlite3'
import { WidgetType, GridLayoutItem } from '@shared/types'
import { generateId } from '@main/utils/id'

export class WidgetRepository {
  private db: Database

  constructor(db: Database) {
    this.db = db
  }

  create(data: Omit<WidgetType, 'id'>): WidgetType {
    const id = generateId()
    const now = Date.now()

    const stmt = this.db.prepare(`
      INSERT INTO Widget (id, dashboard_id, sql_card_id, title, view_mode, position_json, config_json, created_at, updated_at)
      VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
    `)
    stmt.run(
      id, data.dashboardId, data.sqlCardId, data.title,
      data.viewMode, JSON.stringify(data.position),
      data.config ? JSON.stringify(data.config) : null,
      now, now
    )

    return { ...data, id }
  }

  getById(id: string): WidgetType | undefined {
    const stmt = this.db.prepare('SELECT * FROM Widget WHERE id = ?')
    const row = stmt.get(id) as Record<string, unknown> | undefined
    return row ? this.mapRow(row) : undefined
  }

  listByDashboard(dashboardId: string): WidgetType[] {
    const stmt = this.db.prepare('SELECT * FROM Widget WHERE dashboard_id = ? ORDER BY created_at ASC')
    const rows = stmt.all(dashboardId) as Record<string, unknown>[]
    return rows.map(r => this.mapRow(r))
  }

  update(id: string, data: Partial<WidgetType>): WidgetType {
    const sets: string[] = []
    const values: unknown[] = []

    if (data.title !== undefined) { sets.push('title = ?'); values.push(data.title) }
    if (data.viewMode !== undefined) { sets.push('view_mode = ?'); values.push(data.viewMode) }
    if (data.position !== undefined) { sets.push('position_json = ?'); values.push(JSON.stringify(data.position)) }
    if (data.config !== undefined) { sets.push('config_json = ?'); values.push(data.config ? JSON.stringify(data.config) : null) }
    values.push(Date.now())
    values.push(id)

    const stmt = this.db.prepare(`UPDATE Widget SET ${sets.join(', ')}, updated_at = ? WHERE id = ?`)
    stmt.run(...values)

    return this.getById(id)!
  }

  delete(id: string): void {
    this.db.prepare('DELETE FROM Widget WHERE id = ?').run(id)
  }

  private mapRow(row: Record<string, unknown>): WidgetType {
    return {
      id: row.id as string,
      dashboardId: row.dashboard_id as string,
      sqlCardId: row.sql_card_id as string,
      title: row.title as string,
      viewMode: row.view_mode as WidgetType['viewMode'],
      position: JSON.parse(row.position_json as string) as GridLayoutItem,
      config: row.config_json ? JSON.parse(row.config_json as string) : undefined
    }
  }
}
