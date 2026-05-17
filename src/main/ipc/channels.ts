export const DA_LLM = 'da:llm' as const
export const DA_MCP = 'da:mcp' as const
export const DA_CHAT = 'da:chat' as const
export const DA_DASHBOARD = 'da:dashboard' as const
export const DA_DB = 'da:db' as const
export const DA_SHARE = 'da:share' as const
export const DA_APP = 'da:app' as const

export type IpcChannel =
  | typeof DA_LLM
  | typeof DA_MCP
  | typeof DA_CHAT
  | typeof DA_DASHBOARD
  | typeof DA_DB
  | typeof DA_SHARE
  | typeof DA_APP
