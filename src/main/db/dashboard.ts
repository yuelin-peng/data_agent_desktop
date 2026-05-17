import { Database } from 'better-sqlite3'
import { DashboardType, GridLayoutItem } from '@shared/types'
import { generateId } from '@main/utils/id'

export class DashboardRepository {
  private db: Database

  constructor(db: Database) {
    this.db = db
  }

  create(name: string, description?: string): DashboardType {
    const id = generateId()
    const now = Date.now()

    const stmt = this.db.prepare(`
      INSERT INTO Dashboard (id, name, description, layout_json, created_at, updated_at)
      VALUES (?, ?, ?, ?, ?, ?)
    `)
    stmt.run(id, name, description || null, '[]', now, now)

    return {
      id,
      name,
      description,
      layout: []
    }
  }

  getById(id: string): DashboardType | undefined {
    const stmt = this.db.prepare('SELECT * FROM Dashboard WHERE id = ?')
    const row = stmt.get(id) as Record<string, unknown> | undefined
    return row ? this.mapRow(row) : undefined
  }

  list(): DashboardType[] {
    const stmt = this.db.prepare('SELECT * FROM Dashboard ORDER BY updated_at DESC')
    const rows = stmt.all() as Record<string, unknown>[]
    return rows.map(r => this.mapRow(r))
  }

  rename(id: string, name: string): DashboardType {
    this.db.prepare('UPDATE Dashboard SET name = ?, updated_at = ? WHERE id = ?')
      .run(name, Date.now(), id)
    return this.getById(id)!
  }

  updateLayout(id: string, layout: GridLayoutItem[]): void {
    this.db.prepare('UPDATE Dashboard SET layout_json = ?, updated_at = ? WHERE id = ?')
      .run(JSON.stringify(layout), Date.now(), id)
  }

  delete(id: string): void {
    this.db.prepare('DELETE FROM Widget WHERE dashboard_id = ?').run(id)
    this.db.prepare('DELETE FROM Dashboard WHERE id = ?').run(id)
  }

  private mapRow(row: Record<string, unknown>): DashboardType {
    return {
      id: row.id as string,
      name: row.name as string,
      description: row.description as string | undefined,
      layout: JSON.parse(row.layout_json as string) as GridLayoutItem[]
    }
  }
}
