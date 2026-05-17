export interface AuditResult {
  passed: boolean
  reason?: string
}

const DENY_LIST_PATTERNS = [
  /\bDROP\b/i,
  /\bDELETE\b/i,
  /\bTRUNCATE\b/i,
  /\bINSERT\b/i,
  /\bUPDATE\b/i,
  /\bCREATE\b/i,
  /\bALTER\b/i,
  /\bGRANT\b/i,
  /\bREVOKE\b/i,
  /\bEXEC\b/i,
  /\bEXECUTE\b/i,
  /;/g  // Multiple statements
]

const ALLOW_LIST_PATTERN = /^\s*SELECT\s+.*\s+FROM\s+\w+/i

export function auditSql(sql: string): AuditResult {
  const normalized = sql.trim()

  if (!normalized) {
    return { passed: false, reason: 'Empty SQL statement' }
  }

  // Must start with SELECT
  if (!ALLOW_LIST_PATTERN.test(normalized)) {
    return { passed: false, reason: 'Only SELECT statements are permitted' }
  }

  // Check deny-list patterns
  for (const pattern of DENY_LIST_PATTERNS) {
    if (pattern.test(normalized)) {
      return { passed: false, reason: `SQL contains forbidden pattern: ${pattern.source}` }
    }
  }

  return { passed: true }
}
