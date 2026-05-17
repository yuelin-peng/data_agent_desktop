import { ipcMain } from 'electron'
import { DA_DASHBOARD } from '../channels'
import { DashboardRepository } from '../../db/dashboard'
import { WidgetRepository } from '../../db/widget'
import { DashboardType, GridLayoutItem, WidgetType } from '@shared/types'

export function registerDashboardHandlers(
  dashboardRepo: DashboardRepository,
  widgetRepo: WidgetRepository
): void {
  ipcMain.handle(`${DA_DASHBOARD}:listDashboards`, async (): Promise<DashboardType[]> => {
    return dashboardRepo.list()
  })

  ipcMain.handle(`${DA_DASHBOARD}:createDashboard`, async (_event, name: string, description?: string): Promise<DashboardType> => {
    return dashboardRepo.create(name, description)
  })

  ipcMain.handle(`${DA_DASHBOARD}:renameDashboard`, async (_event, id: string, name: string): Promise<DashboardType> => {
    return dashboardRepo.rename(id, name)
  })

  ipcMain.handle(`${DA_DASHBOARD}:deleteDashboard`, async (_event, id: string): Promise<void> => {
    dashboardRepo.delete(id)
  })

  ipcMain.handle(`${DA_DASHBOARD}:getDashboard`, async (_event, id: string): Promise<{ dashboard: DashboardType; widgets: WidgetType[] }> => {
    const dashboard = dashboardRepo.getById(id)
    if (!dashboard) throw new Error('Dashboard not found')
    const widgets = widgetRepo.listByDashboard(id)
    return { dashboard, widgets }
  })

  ipcMain.handle(`${DA_DASHBOARD}:updateLayout`, async (_event, dashboardId: string, layout: GridLayoutItem[]): Promise<void> => {
    dashboardRepo.updateLayout(dashboardId, layout)
  })

  ipcMain.handle(`${DA_DASHBOARD}:updateWidget`, async (_event, widget: Partial<WidgetType> & { id: string }): Promise<WidgetType> => {
    return widgetRepo.update(widget.id, widget)
  })

  ipcMain.handle(`${DA_DASHBOARD}:deleteWidget`, async (_event, widgetId: string): Promise<void> => {
    widgetRepo.delete(widgetId)
  })

  ipcMain.handle(`${DA_DASHBOARD}:toggleViewMode`, async (_event, widgetId: string, viewMode: WidgetType['viewMode']): Promise<WidgetType> => {
    return widgetRepo.update(widgetId, { viewMode })
  })
}
