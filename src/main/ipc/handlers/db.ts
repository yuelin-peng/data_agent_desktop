import { ipcMain } from 'electron'
import { DA_DB } from '../channels'
import { DbConnectionRepository } from '../../db/db-connection'
import { createDriver } from '../../db/drivers'
import { DbConnection, ConnectionTestResult, SchemaInfo } from '@shared/types'

export function registerDbHandlers(dbConnectionRepo: DbConnectionRepository): void {
  ipcMain.handle(`${DA_DB}:listConnections`, async (): Promise<DbConnection[]> => {
    return dbConnectionRepo.list()
  })

  ipcMain.handle(`${DA_DB}:createConnection`, async (_event, config: Omit<DbConnection, 'id'>, password: string): Promise<DbConnection> => {
    return dbConnectionRepo.create({ ...config, password })
  })

  ipcMain.handle(`${DA_DB}:updateConnection`, async (_event, id: string, config: Partial<DbConnection>, password?: string): Promise<DbConnection> => {
    return dbConnectionRepo.update(id, password ? { ...config, password } : config)
  })

  ipcMain.handle(`${DA_DB}:deleteConnection`, async (_event, id: string): Promise<void> => {
    dbConnectionRepo.delete(id)
  })

  function friendlyErrorMessage(err: unknown): string {
    const msg = String(err)
    if (msg.includes('ECONNREFUSED')) {
      return 'Connection refused. Please check that the database is running and the host/port are correct.'
    }
    if (msg.includes('ETIMEDOUT')) {
      return 'Connection timed out. Please check that the host and port are correct and the database is accessible.'
    }
    if (msg.includes('ENOTFOUND')) {
      return 'Host not found. Please check that the host address is correct.'
    }
    if (msg.includes('EHOSTUNREACH')) {
      return 'Host is unreachable. Please check your network connection.'
    }
    if (msg.includes('ECONNRESET')) {
      return 'Connection was reset. The database may have closed the connection.'
    }
    return `Connection failed: ${msg}`
  }

  ipcMain.handle(`${DA_DB}:testConnection`, async (_event, id: string): Promise<ConnectionTestResult> => {
    const conn = dbConnectionRepo.getById(id)
    if (!conn) return { success: false, message: 'Connection not found', latencyMs: 0 }

    const password = dbConnectionRepo.getPassword(id) || ''
    const driver = createDriver(conn.dbType)
    try {
      await driver.connect({
        host: conn.host,
        port: conn.port,
        database: conn.databaseName,
        username: conn.username,
        password
      })
      const result = await driver.test()
      await driver.close()
      return result
    } catch (err) {
      return { success: false, message: friendlyErrorMessage(err), latencyMs: 0 }
    }
  })

  ipcMain.handle(`${DA_DB}:testConnectionConfig`, async (_event, config: Omit<DbConnection, 'id'>, password: string): Promise<ConnectionTestResult> => {
    const driver = createDriver(config.dbType)
    try {
      await driver.connect({
        host: config.host,
        port: config.port,
        database: config.databaseName,
        username: config.username,
        password
      })
      const result = await driver.test()
      await driver.close()
      return result
    } catch (err) {
      return { success: false, message: friendlyErrorMessage(err), latencyMs: 0 }
    }
  })

  ipcMain.handle(`${DA_DB}:getSchema`, async (_event, connectionId: string): Promise<SchemaInfo[]> => {
    const conn = dbConnectionRepo.getById(connectionId)
    if (!conn) return []

    const password = dbConnectionRepo.getPassword(connectionId) || ''
    const driver = createDriver(conn.dbType)
    try {
      await driver.connect({
        host: conn.host,
        port: conn.port,
        database: conn.databaseName,
        username: conn.username,
        password
      })
      const schema = await driver.getSchema()
      await driver.close()
      return schema
    } catch {
      return []
    }
  })

  ipcMain.handle(`${DA_DB}:refreshSchema`, async (_event, connectionId: string): Promise<SchemaInfo[]> => {
    // Same as getSchema for now; could add cache invalidation logic
    const conn = dbConnectionRepo.getById(connectionId)
    if (!conn) return []

    const password = dbConnectionRepo.getPassword(connectionId) || ''
    const driver = createDriver(conn.dbType)
    try {
      await driver.connect({
        host: conn.host,
        port: conn.port,
        database: conn.databaseName,
        username: conn.username,
        password
      })
      const schema = await driver.getSchema()
      await driver.close()
      return schema
    } catch {
      return []
    }
  })
}
