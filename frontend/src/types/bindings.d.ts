declare module '../../bindings/github.com/dataagent/desktop/internal/app' {
  export function ConnectionTest(profile: {
    id?: string
    name?: string
    dbType: string
    host?: string
    port?: number
    databaseName?: string
    username?: string
    password?: string
  }): Promise<{
    success: boolean
    message: string
    latencyMs: number
  }>
}
