import { ipcMain, dialog, clipboard, nativeImage } from 'electron'
import { DA_SHARE } from '../channels'
import { ShareImageRequest, ShareImageResult } from '@shared/types'

export function registerShareHandlers(): void {
  ipcMain.handle(`${DA_SHARE}:captureImage`, async (_event, _request: ShareImageRequest): Promise<ShareImageResult> => {
    // Placeholder: actual implementation would use html-to-image in renderer
    // and send the result back. For now, return empty result.
    return {
      blob: new Uint8Array(),
      width: 0,
      height: 0
    }
  })

  ipcMain.handle(`${DA_SHARE}:saveToFile`, async (_event, blob: Uint8Array, format: 'png' | 'jpeg'): Promise<string> => {
    const result = await dialog.showSaveDialog({
      filters: [
        { name: format.toUpperCase(), extensions: [format] }
      ]
    })

    if (result.canceled || !result.filePath) {
      throw new Error('Save cancelled')
    }

    const fs = require('fs')
    fs.writeFileSync(result.filePath, Buffer.from(blob))
    return result.filePath
  })

  ipcMain.handle(`${DA_SHARE}:copyToClipboard`, async (_event, blob: Uint8Array): Promise<void> => {
    const image = nativeImage.createFromBuffer(Buffer.from(blob))
    clipboard.writeImage(image)
  })
}
