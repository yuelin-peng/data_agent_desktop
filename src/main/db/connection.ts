import Database from 'better-sqlite3'
import { app } from 'electron'
import path from 'path'
import fs from 'fs'

const DB_DIR = path.join(app.getPath('home'), '.dataagent', 'v2')
const DB_PATH = path.join(DB_DIR, 'data-agent.db')

export function getDatabase(): Database.Database {
  if (!fs.existsSync(DB_DIR)) {
    fs.mkdirSync(DB_DIR, { recursive: true })
  }
  const db = new Database(DB_PATH)
  db.pragma('journal_mode = WAL')
  db.pragma('foreign_keys = ON')
  return db
}

export function closeDatabase(db: Database.Database): void {
  db.close()
}
