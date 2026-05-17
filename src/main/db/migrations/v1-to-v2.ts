import { app } from 'electron'
import fs from 'fs'
import path from 'path'
import { Database } from 'better-sqlite3'
import { generateId } from '@main/utils/id'
// getDatabase imported if needed for manual migration

const V1_DIR = path.join(app.getPath('home'), '.dataagent')
const BACKUP_DIR = path.join(V1_DIR, '.backup-v1')

export function detectV1Data(): boolean {
  return fs.existsSync(V1_DIR) && !fs.existsSync(path.join(V1_DIR, 'v2'))
}

export function migrateV1ToV2(db: Database): void {
  if (!detectV1Data()) return

  const collections = ['connections', 'queries', 'dashboards', 'aliases', 'metrics', 'documents']

  for (const collection of collections) {
    const filePath = path.join(V1_DIR, `${collection}.json`)
    if (fs.existsSync(filePath)) {
      try {
        const data = JSON.parse(fs.readFileSync(filePath, 'utf-8'))
        migrateCollection(db, collection, data)
      } catch (err) {
        console.error(`Failed to migrate ${collection}:`, err)
      }
    }
  }

  // Mark migration complete
  const stmt = db.prepare('INSERT OR REPLACE INTO AppConfig (key, value, updated_at) VALUES (?, ?, ?)')
  stmt.run('migration_version', JSON.stringify('v2.0.0'), Date.now())

  // Backup old data
  if (!fs.existsSync(BACKUP_DIR)) {
    fs.mkdirSync(BACKUP_DIR, { recursive: true })
  }
  for (const collection of collections) {
    const src = path.join(V1_DIR, `${collection}.json`)
    if (fs.existsSync(src)) {
      fs.renameSync(src, path.join(BACKUP_DIR, `${collection}.json`))
    }
  }
}

function migrateCollection(db: Database, collection: string, data: unknown[]): void {
  switch (collection) {
    case 'connections':
      migrateConnections(db, data)
      break
    case 'dashboards':
      migrateDashboards(db, data)
      break
    case 'queries':
      migrateQueries(db, data)
      break
    case 'aliases':
      migrateAliases(db, data)
      break
    case 'metrics':
      migrateMetrics(db, data)
      break
  }
}

function migrateConnections(db: Database, data: unknown[]): void {
  const stmt = db.prepare(`
    INSERT INTO DbConnection (id, name, db_type, host, port, database_name, username, password_encrypted, created_at, updated_at)
    VALUES (?, ?, ?, ?, ?, ?, ?, NULL, ?, ?)
  `)
  for (const item of data) {
    const conn = item as Record<string, unknown>
    stmt.run(
      conn.id || generateId(),
      conn.name || 'Migrated Connection',
      conn.type || 'mysql',
      conn.host || 'localhost',
      conn.port || 3306,
      conn.database || '',
      conn.username || '',
      Date.now(),
      Date.now()
    )
  }
}

function migrateDashboards(db: Database, data: unknown[]): void {
  const dashStmt = db.prepare(`
    INSERT INTO Dashboard (id, name, description, layout_json, created_at, updated_at)
    VALUES (?, ?, ?, ?, ?, ?)
  `)
  for (const item of data) {
    const dash = item as Record<string, unknown>
    dashStmt.run(
      dash.id || generateId(),
      dash.name || 'Migrated Dashboard',
      dash.description || null,
      JSON.stringify(dash.layout || []),
      Date.now(),
      Date.now()
    )
  }
}

function migrateQueries(db: Database, data: unknown[]): void {
  const stmt = db.prepare(`
    INSERT INTO SqlCard (id, sql, title, explanation, execution_status, created_at)
    VALUES (?, ?, ?, ?, 'success', ?)
  `)
  for (const item of data) {
    const q = item as Record<string, unknown>
    stmt.run(
      q.id || generateId(),
      q.sql || '',
      q.title || 'Migrated Query',
      q.description || null,
      Date.now()
    )
  }
}

function migrateAliases(db: Database, data: unknown[]): void {
  const stmt = db.prepare(`
    INSERT INTO FieldAlias (id, connection_id, table_name, column_name, alias, description, created_at)
    VALUES (?, ?, ?, ?, ?, ?, ?)
  `)
  for (const item of data) {
    const a = item as Record<string, unknown>
    stmt.run(
      a.id || generateId(),
      a.connectionId || '',
      a.tableName || '',
      a.columnName || '',
      a.alias || '',
      a.description || null,
      Date.now()
    )
  }
}

function migrateMetrics(db: Database, data: unknown[]): void {
  const stmt = db.prepare(`
    INSERT INTO BusinessMetric (id, connection_id, name, description, formula, created_at)
    VALUES (?, ?, ?, ?, ?, ?)
  `)
  for (const item of data) {
    const m = item as Record<string, unknown>
    stmt.run(
      m.id || generateId(),
      m.connectionId || null,
      m.name || 'Migrated Metric',
      m.description || null,
      m.formula || '',
      Date.now()
    )
  }
}
