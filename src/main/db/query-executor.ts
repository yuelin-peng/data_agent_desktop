import { QueryResult } from '@shared/types'
import { auditSql } from '../security/auditor'
import { AuditLogger } from '../security/audit-log'
import { SqlCardRepository } from '../db/sql-card'
import { QueryResultRepository } from '../db/query-result'
import { createDriver } from '../db/drivers'
import { DbConnectionRepository } from '../db/db-connection'

export class QueryExecutor {
  private dbConnectionRepo: DbConnectionRepository
  private sqlCardRepo: SqlCardRepository
  private queryResultRepo: QueryResultRepository
  private auditLogger: AuditLogger

  constructor(
    dbConnectionRepo: DbConnectionRepository,
    sqlCardRepo: SqlCardRepository,
    queryResultRepo: QueryResultRepository,
    auditLogger: AuditLogger
  ) {
    this.dbConnectionRepo = dbConnectionRepo
    this.sqlCardRepo = sqlCardRepo
    this.queryResultRepo = queryResultRepo
    this.auditLogger = auditLogger
  }

  async execute(sqlCardId: string, connectionId: string): Promise<QueryResult> {
    const sqlCard = this.sqlCardRepo.getById(sqlCardId)
    if (!sqlCard) throw new Error('SQL card not found')

    const audit = auditSql(sqlCard.sql)
    if (!audit.passed) {
      this.sqlCardRepo.update(sqlCardId, { executionStatus: 'blocked' })
      this.auditLogger.logEvent({
        sqlCardId,
        eventType: 'safety_blocked',
        details: { sql: sqlCard.sql, reason: audit.reason }
      })
      throw new Error(`SQL blocked by auditor: ${audit.reason}`)
    }

    this.auditLogger.logEvent({
      sqlCardId,
      eventType: 'safety_passed',
      details: { sql: sqlCard.sql }
    })

    const conn = this.dbConnectionRepo.getById(connectionId)
    if (!conn) throw new Error('Database connection not found')

    const password = this.dbConnectionRepo.getPassword(connectionId) || ''
    const driver = createDriver(conn.dbType)

    const startTime = Date.now()
    try {
      await driver.connect({
        host: conn.host,
        port: conn.port,
        database: conn.databaseName,
        username: conn.username,
        password
      })

      const result = await driver.execute(sqlCard.sql)
      await driver.close()

      const executionTimeMs = Date.now() - startTime
      const queryResult: QueryResult = {
        columns: result.columns,
        rows: result.rows as (string | number | null)[][]
      }

      this.sqlCardRepo.update(sqlCardId, {
        executionStatus: 'success',
        executionTimeMs,
        rowCount: queryResult.rows.length
      })

      this.queryResultRepo.create(sqlCardId, queryResult)

      this.auditLogger.logEvent({
        sqlCardId,
        eventType: 'executed',
        details: { sql: sqlCard.sql, rowCount: queryResult.rows.length, executionTimeMs }
      })

      return queryResult
    } catch (err) {
      this.sqlCardRepo.update(sqlCardId, { executionStatus: 'error' })
      this.auditLogger.logEvent({
        sqlCardId,
        eventType: 'error',
        details: { sql: sqlCard.sql, error: String(err) }
      })
      throw err
    }
  }
}
