import { Database } from 'better-sqlite3'

export interface ContextFragment {
  type: 'schema' | 'mcp_tool' | 'mcp_resource'
  content: string
}

export class ContextBuilder {
  private db: Database

  constructor(db: Database) {
    this.db = db
  }

  buildSchemaContext(connectionId: string): string {
    const stmt = this.db.prepare(`
      SELECT table_name, column_name, data_type, comment
      FROM SchemaCache
      WHERE connection_id = ?
      ORDER BY table_name, column_name
    `)
    const rows = stmt.all(connectionId) as Array<{
      table_name: string
      column_name: string
      data_type: string
      comment: string | null
    }>

    if (rows.length === 0) return ''

    const tables = new Map<string, string[]>()
    for (const row of rows) {
      const cols = tables.get(row.table_name) || []
      cols.push(`${row.column_name} (${row.data_type})${row.comment ? ` -- ${row.comment}` : ''}`)
      tables.set(row.table_name, cols)
    }

    let context = 'Database Schema:\n\n'
    for (const [table, columns] of tables) {
      context += `Table: ${table}\n`
      for (const col of columns) {
        context += `  - ${col}\n`
      }
      context += '\n'
    }

    return context
  }

  buildSystemPrompt(connectionId: string, mcpTools: string[] = []): string {
    const schemaContext = this.buildSchemaContext(connectionId)
    let prompt = `You are a SQL expert assistant. Generate SQL queries based on natural language questions.\n\n`

    if (schemaContext) {
      prompt += schemaContext + '\n'
    }

    if (mcpTools.length > 0) {
      prompt += `Available MCP Tools:\n${mcpTools.join('\n')}\n\n`
    }

    prompt += `Rules:\n- Only generate SELECT statements\n- Use proper table and column names from the schema\n- Wrap SQL in \`\`\`sql code blocks\n- Provide a brief explanation after the SQL\n`

    return prompt
  }
}
