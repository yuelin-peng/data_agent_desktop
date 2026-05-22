/**
 * Wails v3 Runtime Utilities
 * 
 * Wails v3 uses generated ES module bindings, not window.go
 * Bindings are generated with: wails3 generate bindings ./...
 */

/** Check if running inside Wails webview */
export const isWails = typeof window !== 'undefined' && 'wails' in window

/** Check if Wails runtime is available */
export function checkWailsRuntime(): boolean {
  return isWails
}
