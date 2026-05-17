// Node.js 16 crypto.getRandomValues polyfill for Vite/Vitest compatibility
const crypto = require('crypto')

if (!crypto.getRandomValues) {
  crypto.getRandomValues = function(array) {
    if (!array) return array
    const bytes = crypto.randomBytes(array.byteLength)
    const view = new Uint8Array(array.buffer, array.byteOffset, array.byteLength)
    view.set(bytes)
    return array
  }
}
