import { Database } from 'better-sqlite3'

export function initializeSchema(db: Database): void {
  db.exec(`
    CREATE TABLE IF NOT EXISTS AppConfig (
      key TEXT PRIMARY KEY,
      value TEXT NOT NULL,
      updated_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now'))
    );

    CREATE TABLE IF NOT EXISTS LlmProvider (
      id TEXT PRIMARY KEY,
      name TEXT NOT NULL,
      provider_type TEXT NOT NULL CHECK(provider_type IN ('openai', 'anthropic', 'ollama', 'deepseek', 'kimi', 'custom')),
      api_key_encrypted BLOB,
      base_url TEXT,
      model_name TEXT NOT NULL,
      temperature REAL NOT NULL CHECK(temperature BETWEEN 0.0 AND 2.0),
      is_default INTEGER NOT NULL DEFAULT 0,
      created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now'))
    );

    CREATE TABLE IF NOT EXISTS McpServer (
      id TEXT PRIMARY KEY,
      name TEXT NOT NULL,
      transport_type TEXT NOT NULL CHECK(transport_type IN ('stdio', 'sse')),
      command TEXT,
      args TEXT,
      env TEXT,
      sse_url TEXT,
      status TEXT NOT NULL DEFAULT 'disconnected' CHECK(status IN ('connected', 'disconnected', 'error')),
      last_error TEXT,
      created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now'))
    );

    CREATE TABLE IF NOT EXISTS DbConnection (
      id TEXT PRIMARY KEY,
      name TEXT NOT NULL,
      db_type TEXT NOT NULL CHECK(db_type IN ('mysql', 'postgres', 'sqlserver', 'sqlite')),
      host TEXT NOT NULL,
      port INTEGER NOT NULL,
      database_name TEXT NOT NULL,
      username TEXT NOT NULL,
      password_encrypted BLOB,
      created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now')),
      updated_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now'))
    );

    CREATE TABLE IF NOT EXISTS SchemaCache (
      id TEXT PRIMARY KEY,
      connection_id TEXT NOT NULL REFERENCES DbConnection(id) ON DELETE CASCADE,
      table_name TEXT NOT NULL,
      column_name TEXT NOT NULL,
      data_type TEXT NOT NULL,
      comment TEXT,
      sample_values TEXT,
      keywords TEXT,
      updated_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now'))
    );

    CREATE INDEX IF NOT EXISTS idx_schema_keywords ON SchemaCache(keywords);

    CREATE TABLE IF NOT EXISTS FieldAlias (
      id TEXT PRIMARY KEY,
      connection_id TEXT NOT NULL REFERENCES DbConnection(id) ON DELETE CASCADE,
      table_name TEXT NOT NULL,
      column_name TEXT NOT NULL,
      alias TEXT NOT NULL,
      description TEXT,
      created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now'))
    );

    CREATE TABLE IF NOT EXISTS BusinessMetric (
      id TEXT PRIMARY KEY,
      connection_id TEXT REFERENCES DbConnection(id) ON DELETE SET NULL,
      name TEXT NOT NULL,
      description TEXT,
      formula TEXT NOT NULL,
      created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now'))
    );

    CREATE TABLE IF NOT EXISTS ChatSession (
      id TEXT PRIMARY KEY,
      title TEXT NOT NULL,
      connection_id TEXT NOT NULL REFERENCES DbConnection(id) ON DELETE CASCADE,
      llm_provider_id TEXT NOT NULL REFERENCES LlmProvider(id) ON DELETE CASCADE,
      created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now')),
      updated_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now'))
    );

    CREATE TABLE IF NOT EXISTS ChatMessage (
      id TEXT PRIMARY KEY,
      session_id TEXT NOT NULL REFERENCES ChatSession(id) ON DELETE CASCADE,
      role TEXT NOT NULL CHECK(role IN ('user', 'assistant', 'system')),
      content TEXT NOT NULL,
      sql_card_id TEXT,
      created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now'))
    );

    CREATE TABLE IF NOT EXISTS SqlCard (
      id TEXT PRIMARY KEY,
      sql TEXT NOT NULL,
      title TEXT NOT NULL,
      explanation TEXT,
      execution_status TEXT NOT NULL DEFAULT 'pending' CHECK(execution_status IN ('pending', 'success', 'error', 'blocked')),
      execution_time_ms INTEGER,
      row_count INTEGER,
      pinned_to_dashboard_id TEXT,
      created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now'))
    );

    CREATE TABLE IF NOT EXISTS QueryResult (
      id TEXT PRIMARY KEY,
      sql_card_id TEXT NOT NULL REFERENCES SqlCard(id) ON DELETE CASCADE,
      columns TEXT NOT NULL,
      rows TEXT NOT NULL,
      created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now'))
    );

    CREATE TABLE IF NOT EXISTS Dashboard (
      id TEXT PRIMARY KEY,
      name TEXT NOT NULL,
      description TEXT,
      layout_json TEXT NOT NULL DEFAULT '[]',
      created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now')),
      updated_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now'))
    );

    CREATE TABLE IF NOT EXISTS Widget (
      id TEXT PRIMARY KEY,
      dashboard_id TEXT NOT NULL REFERENCES Dashboard(id) ON DELETE CASCADE,
      sql_card_id TEXT REFERENCES SqlCard(id) ON DELETE SET NULL,
      title TEXT NOT NULL,
      view_mode TEXT NOT NULL DEFAULT 'table' CHECK(view_mode IN ('table', 'bar', 'line', 'pie', 'kpi')),
      position_json TEXT NOT NULL,
      config_json TEXT,
      created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now')),
      updated_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now'))
    );

    CREATE TABLE IF NOT EXISTS AuditLog (
      id TEXT PRIMARY KEY,
      sql_card_id TEXT REFERENCES SqlCard(id) ON DELETE SET NULL,
      event_type TEXT NOT NULL CHECK(event_type IN ('sql_generated', 'safety_passed', 'safety_blocked', 'executed', 'error')),
      details_json TEXT NOT NULL,
      created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now'))
    );
  `)

  // Migration: expand LlmProvider provider_type CHECK constraint to include 'kimi'
  const tableInfo = db.prepare("SELECT sql FROM sqlite_master WHERE type='table' AND name='LlmProvider'").get() as { sql: string } | undefined
  if (tableInfo && !tableInfo.sql.includes("'kimi'")) {
    db.exec(`
      BEGIN TRANSACTION;
      CREATE TABLE LlmProvider_new (
        id TEXT PRIMARY KEY,
        name TEXT NOT NULL,
        provider_type TEXT NOT NULL CHECK(provider_type IN ('openai', 'anthropic', 'ollama', 'deepseek', 'kimi', 'custom')),
        api_key_encrypted BLOB,
        base_url TEXT,
        model_name TEXT NOT NULL,
        temperature REAL NOT NULL CHECK(temperature BETWEEN 0.0 AND 2.0),
        is_default INTEGER NOT NULL DEFAULT 0,
        created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now'))
      );
      INSERT INTO LlmProvider_new SELECT * FROM LlmProvider;
      DROP TABLE LlmProvider;
      ALTER TABLE LlmProvider_new RENAME TO LlmProvider;
      COMMIT;
    `)
  }
}
