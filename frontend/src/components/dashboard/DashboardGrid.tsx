import React, { useState, useCallback } from 'react'
import { Layout, Layouts, Responsive, WidthProvider } from 'react-grid-layout'

const ResponsiveGridLayout = WidthProvider(Responsive)

interface DashboardGridProps {
  children: React.ReactNode
  layouts: Layouts
  onLayoutChange: (layout: Layout[], layouts: Layouts) => void
}

export const DashboardGrid: React.FC<DashboardGridProps> = ({
  children,
  layouts,
  onLayoutChange,
}) => {
  const [currentLayouts, setCurrentLayouts] = useState<Layouts>(layouts)

  const handleLayoutChange = useCallback(
    (layout: Layout[], allLayouts: Layouts) => {
      setCurrentLayouts(allLayouts)
      onLayoutChange(layout, allLayouts)
    },
    [onLayoutChange]
  )

  return (
    <ResponsiveGridLayout
      className="layout"
      layouts={currentLayouts}
      breakpoints={{ lg: 1200, md: 996, sm: 768, xs: 480, xxs: 0 }}
      cols={{ lg: 12, md: 10, sm: 6, xs: 4, xxs: 2 }}
      rowHeight={60}
      onLayoutChange={handleLayoutChange}
      draggableHandle=".drag-handle"
    >
      {children}
    </ResponsiveGridLayout>
  )
}

export default DashboardGrid
