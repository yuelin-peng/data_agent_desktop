import { Database } from 'better-sqlite3'
import { LlmProviderConfig } from '@shared/types'
import { encryptCredential, decryptCredential } from '@main/security/keychain'
import { generateId } from '@main/utils/id'

export class LlmProviderRepository {
  private db: Database

  constructor(db: Database) {
    this.db = db
  }

  create(data: Omit<LlmProviderConfig, 'id'> & { apiKey?: string }): LlmProviderConfig {
    const id = generateId()
    const apiKeyEncrypted = data.apiKey ? encryptCredential(data.apiKey) : null

    const stmt = this.db.prepare(`
      INSERT INTO LlmProvider (id, name, provider_type, api_key_encrypted, base_url, model_name, temperature, is_default, created_at)
      VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
    `)
    stmt.run(
      id, data.name, data.providerType, apiKeyEncrypted,
      data.baseUrl, data.modelName, data.temperature,
      data.isDefault ? 1 : 0, Date.now()
    )

    return this.getById(id)!
  }

  getById(id: string): LlmProviderConfig | undefined {
    const stmt = this.db.prepare('SELECT * FROM LlmProvider WHERE id = ?')
    const row = stmt.get(id) as Record<string, unknown> | undefined
    return row ? this.mapRow(row) : undefined
  }

  list(): LlmProviderConfig[] {
    const stmt = this.db.prepare('SELECT * FROM LlmProvider ORDER BY created_at DESC')
    const rows = stmt.all() as Record<string, unknown>[]
    return rows.map(r => this.mapRow(r))
  }

  update(id: string, data: Partial<LlmProviderConfig> & { apiKey?: string }): LlmProviderConfig {
    const sets: string[] = []
    const values: unknown[] = []

    if (data.name !== undefined) { sets.push('name = ?'); values.push(data.name) }
    if (data.providerType !== undefined) { sets.push('provider_type = ?'); values.push(data.providerType) }
    if (data.apiKey !== undefined) {
      sets.push('api_key_encrypted = ?')
      values.push(encryptCredential(data.apiKey))
    }
    if (data.baseUrl !== undefined) { sets.push('base_url = ?'); values.push(data.baseUrl) }
    if (data.modelName !== undefined) { sets.push('model_name = ?'); values.push(data.modelName) }
    if (data.temperature !== undefined) { sets.push('temperature = ?'); values.push(data.temperature) }
    if (data.isDefault !== undefined) { sets.push('is_default = ?'); values.push(data.isDefault ? 1 : 0) }
    values.push(id)

    const stmt = this.db.prepare(`UPDATE LlmProvider SET ${sets.join(', ')} WHERE id = ?`)
    stmt.run(...values)

    return this.getById(id)!
  }

  delete(id: string): void {
    const stmt = this.db.prepare('DELETE FROM LlmProvider WHERE id = ?')
    stmt.run(id)
  }

  setDefault(id: string): void {
    this.db.prepare('UPDATE LlmProvider SET is_default = 0').run()
    this.db.prepare('UPDATE LlmProvider SET is_default = 1 WHERE id = ?').run(id)
  }

  getApiKey(id: string): string | null {
    const stmt = this.db.prepare('SELECT api_key_encrypted FROM LlmProvider WHERE id = ?')
    const row = stmt.get(id) as { api_key_encrypted: Buffer } | undefined
    if (!row?.api_key_encrypted) return null
    return decryptCredential(row.api_key_encrypted)
  }

  private mapRow(row: Record<string, unknown>): LlmProviderConfig {
    return {
      id: row.id as string,
      name: row.name as string,
      providerType: row.provider_type as LlmProviderConfig['providerType'],
      baseUrl: (row.base_url as string) || '',
      modelName: row.model_name as string,
      temperature: row.temperature as number,
      isDefault: row.is_default === 1
    }
  }
}
