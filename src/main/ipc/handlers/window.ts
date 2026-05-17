import { ipcMain, BrowserWindow } from 'electron'
import { DA_APP } from '../../ipc/channels'

export function registerWindowHandlers(): void {
  ipcMain.handle(`${DA_APP}:minimizeWindow`, () => {
    const win = BrowserWindow.getFocusedWindow()
    win?.minimize()
  })

  ipcMain.handle(`${DA_APP}:maximizeWindow`, () => {
    const win = BrowserWindow.getFocusedWindow()
    if (win?.isMaximized()) {
      win.unmaximize()
    } else {
      win?.maximize()
    }
  })

  ipcMain.handle(`${DA_APP}:closeWindow`, () => {
    const win = BrowserWindow.getFocusedWindow()
    win?.close()
  })

  ipcMain.handle(`${DA_APP}:isMaximized`, () => {
    const win = BrowserWindow.getFocusedWindow()
    return win?.isMaximized() || false
  })
}
