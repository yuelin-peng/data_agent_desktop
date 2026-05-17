import { ipcMain, BrowserWindow } from 'electron'
import { DA_CHAT } from '../channels'
import { generateId } from '@main/utils/id'
import { ChatSessionRepository } from '../../db/chat-session'
import { SqlCardRepository } from '../../db/sql-card'
import { QueryResultRepository } from '../../db/query-result'
import { LlmProviderRepository } from '../../db/llm-provider'
import { llmProviderManager } from '../../llm/providers'
import { auditSql } from '../../security/auditor'
import { AuditLogger } from '../../security/audit-log'
import { ChatRequest, ChatMessageType, SqlCard, QueryResult } from '@shared/types'

export function registerChatHandlers(
  chatRepo: ChatSessionRepository,
  sqlCardRepo: SqlCardRepository,
  queryResultRepo: QueryResultRepository,
  llmRepo: LlmProviderRepository,
  auditLogger: AuditLogger
): void {
  ipcMain.handle(`${DA_CHAT}:createSession`, async (_event, connectionId: string, providerId: string) => {
    return chatRepo.create({
      title: 'New Chat',
      connectionId,
      llmProviderId: providerId
    })
  })

  ipcMain.handle(`${DA_CHAT}:listSessions`, async (_event, limit?: number) => {
    return chatRepo.list(limit)
  })

  ipcMain.handle(`${DA_CHAT}:getSession`, async (_event, sessionId: string) => {
    return chatRepo.getById(sessionId)
  })

  ipcMain.handle(`${DA_CHAT}:deleteSession`, async (_event, sessionId: string) => {
    chatRepo.delete(sessionId)
  })

  ipcMain.handle(`${DA_CHAT}:renameSession`, async (_event, sessionId: string, title: string) => {
    return chatRepo.rename(sessionId, title)
  })

  ipcMain.handle(`${DA_CHAT}:sendMessage`, async (event, request: ChatRequest) => {
    const session = chatRepo.getById(request.sessionId)
    if (!session) throw new Error('Session not found')

    // Save user message
    chatRepo.addMessage(request.sessionId, {
      role: 'user',
      content: request.naturalLanguage
    })

    // Get provider and generate response
    const provider = llmRepo.getById(request.providerId)
    if (!provider) throw new Error('Provider not found')

    const apiKey = llmRepo.getApiKey(provider.id)
    if (!apiKey) throw new Error('API key not found')

    const messages: ChatMessageType[] = [
      ...session.messages,
      { id: 'temp', role: 'user', content: request.naturalLanguage, createdAt: Date.now() }
    ]

    const window = BrowserWindow.fromWebContents(event.sender)
    let fullContent = ''

    const onChunk = (chunk: { content: string; done: boolean }) => {
      if (!chunk.done) {
        fullContent += chunk.content
        window?.webContents.send(`${DA_CHAT}:onMessage`, {
          id: generateId(),
          role: 'assistant',
          content: chunk.content,
          createdAt: Date.now()
        })
      } else {
        llmProviderManager.off('streamChunk', onChunk)

        // Save assistant message
        chatRepo.addMessage(request.sessionId, {
          role: 'assistant',
          content: fullContent
        })

        // Extract SQL if present
        const sqlMatch = fullContent.match(/```sql\n([\s\S]*?)\n```/)
        if (sqlMatch) {
          const sql = sqlMatch[1].trim()
          const sqlCard = sqlCardRepo.create({
            sql,
            title: 'Generated Query',
            explanation: fullContent.replace(sqlMatch[0], '').trim(),
            executionStatus: 'pending'
          })

          auditLogger.logEvent({
            sqlCardId: sqlCard.id,
            eventType: 'sql_generated',
            details: { sql, sessionId: request.sessionId }
          })

          window?.webContents.send(`${DA_CHAT}:onSqlCard`, sqlCard)
        }
      }
    }

    llmProviderManager.on('streamChunk', onChunk)

    try {
      await llmProviderManager.generateStream(
        provider,
        apiKey,
        { providerId: request.providerId, messages, stream: true }
      )

      if (!fullContent) {
        window?.webContents.send(`${DA_CHAT}:onMessage`, {
          id: generateId(),
          role: 'assistant',
          content: '⚠️ The assistant returned an empty response. Please check your API key and provider settings.',
          createdAt: Date.now()
        })
      }
    } catch (err) {
      const message = err instanceof Error ? err.message : String(err)
      window?.webContents.send(`${DA_CHAT}:onMessage`, {
        id: generateId(),
        role: 'assistant',
        content: `⚠️ Error: ${message}`,
        createdAt: Date.now()
      })
    } finally {
      llmProviderManager.off('streamChunk', onChunk)
    }
  })

  ipcMain.handle(`${DA_CHAT}:executeSql`, async (_event, sqlCardId: string): Promise<QueryResult> => {
    const sqlCard = sqlCardRepo.getById(sqlCardId)
    if (!sqlCard) throw new Error('SQL card not found')

    const audit = auditSql(sqlCard.sql)
    if (!audit.passed) {
      sqlCardRepo.update(sqlCardId, { executionStatus: 'blocked' })
      auditLogger.logEvent({
        sqlCardId,
        eventType: 'safety_blocked',
        details: { sql: sqlCard.sql, reason: audit.reason }
      })
      throw new Error(`SQL blocked by auditor: ${audit.reason}`)
    }

    auditLogger.logEvent({
      sqlCardId,
      eventType: 'safety_passed',
      details: { sql: sqlCard.sql }
    })

    // Placeholder: would execute via DB driver
    const result: QueryResult = { columns: [], rows: [] }
    sqlCardRepo.update(sqlCardId, { executionStatus: 'success', rowCount: 0 })
    queryResultRepo.create(sqlCardId, result)

    auditLogger.logEvent({
      sqlCardId,
      eventType: 'executed',
      details: { sql: sqlCard.sql, rowCount: 0 }
    })

    return result
  })

  ipcMain.handle(`${DA_CHAT}:editSql`, async (_event, sqlCardId: string, newSql: string): Promise<SqlCard> => {
    return sqlCardRepo.update(sqlCardId, { sql: newSql, executionStatus: 'pending' })
  })

  ipcMain.handle(`${DA_CHAT}:pinToDashboard`, async (_event, sqlCardId: string, dashboardId?: string) => {
    sqlCardRepo.pinToDashboard(sqlCardId, dashboardId || '')
    return { id: sqlCardId, pinnedToDashboardId: dashboardId || null }
  })
}
