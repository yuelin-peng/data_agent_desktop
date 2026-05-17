import { safeStorage } from 'electron'

export function encryptCredential(plainText: string): Buffer {
  if (!safeStorage.isEncryptionAvailable()) {
    throw new Error('OS encryption (safeStorage) is not available')
  }
  return safeStorage.encryptString(plainText)
}

export function decryptCredential(encrypted: Buffer): string {
  if (!safeStorage.isEncryptionAvailable()) {
    throw new Error('OS encryption (safeStorage) is not available')
  }
  return safeStorage.decryptString(encrypted)
}
