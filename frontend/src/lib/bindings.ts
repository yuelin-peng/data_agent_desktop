// Re-export generated Wails v3 bindings for easier imports
// Run `wails3 generate bindings ./...` to regenerate after Go API changes
export * from './bindings/github.com/dataagent/desktop/internal/app/app.js'
export * as model from './bindings/github.com/dataagent/desktop/internal/model/models.js'

// Re-export event utilities
export { Events } from '@wailsio/runtime'
