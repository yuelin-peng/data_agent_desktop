import { Database } from 'better-sqlite3'
import { ChatSession, ChatMessageType } from '@shared/types'
import { generateId } from '@main/utils/id'

export class ChatSessionRepository {
  private db: Database

  constructor(db: Database) {
    this.db = db
  }

  create(data: { title: string; connectionId: string; llmProviderId: string }): ChatSession {
    const id = generateId()
    const now = Date.now()

    const stmt = this.db.prepare(`
      INSERT INTO ChatSession (id, title, connection_id, llm_provider_id, created_at, updated_at)
      VALUES (?, ?, ?, ?, ?, ?)
    `)
    stmt.run(id, data.title, data.connectionId, data.llmProviderId, now, now)

    return {
      id,
      title: data.title,
      connectionId: data.connectionId,
      llmProviderId: data.llmProviderId,
      createdAt: now,
      updatedAt: now
    }
  }

  getById(id: string): (ChatSession & { messages: ChatMessageType[] }) | undefined {
    const sessionStmt = this.db.prepare('SELECT * FROM ChatSession WHERE id = ?')
    const sessionRow = sessionStmt.get(id) as Record<string, unknown> | undefined
    if (!sessionRow) return undefined

    const msgStmt = this.db.prepare('SELECT * FROM ChatMessage WHERE session_id = ? ORDER BY created_at ASC')
    const msgRows = msgStmt.all(id) as Record<string, unknown>[]

    return {
      id: sessionRow.id as string,
      title: sessionRow.title as string,
      connectionId: sessionRow.connection_id as string,
      llmProviderId: sessionRow.llm_provider_id as string,
      createdAt: sessionRow.created_at as number,
      updatedAt: sessionRow.updated_at as number,
      messages: msgRows.map(r => ({
        id: r.id as string,
        role: r.role as ChatMessageType['role'],
        content: r.content as string,
        sqlCardId: r.sql_card_id as string | undefined,
        createdAt: r.created_at as number
      }))
    }
  }

  list(limit: number = 50): ChatSession[] {
    const stmt = this.db.prepare('SELECT * FROM ChatSession ORDER BY updated_at DESC LIMIT ?')
    const rows = stmt.all(limit) as Record<string, unknown>[]
    return rows.map(r => ({
      id: r.id as string,
      title: r.title as string,
      connectionId: r.connection_id as string,
      llmProviderId: r.llm_provider_id as string,
      createdAt: r.created_at as number,
      updatedAt: r.updated_at as number
    }))
  }

  addMessage(sessionId: string, message: Omit<ChatMessageType, 'id' | 'createdAt'>): ChatMessageType {
    const id = generateId()
    const now = Date.now()

    const stmt = this.db.prepare(`
      INSERT INTO ChatMessage (id, session_id, role, content, sql_card_id, created_at)
      VALUES (?, ?, ?, ?, ?, ?)
    `)
    stmt.run(id, sessionId, message.role, message.content, message.sqlCardId || null, now)

    this.db.prepare('UPDATE ChatSession SET updated_at = ? WHERE id = ?').run(now, sessionId)

    return {
      id,
      role: message.role,
      content: message.content,
      sqlCardId: message.sqlCardId,
      createdAt: now
    }
  }

  rename(id: string, title: string): ChatSession {
    const now = Date.now()
    this.db.prepare('UPDATE ChatSession SET title = ?, updated_at = ? WHERE id = ?').run(title, now, id)
    return this.getById(id)!
  }

  delete(id: string): void {
    this.db.prepare('DELETE FROM ChatMessage WHERE session_id = ?').run(id)
    this.db.prepare('DELETE FROM ChatSession WHERE id = ?').run(id)
  }
}
