declare module 'react-grid-layout' {
  import * as React from 'react'

  export interface Layout {
    i: string
    x: number
    y: number
    w: number
    h: number
    minW?: number
    maxW?: number
    minH?: number
    maxH?: number
    static?: boolean
    isDraggable?: boolean
    isResizable?: boolean
  }

  export interface Layouts {
    lg?: Layout[]
    md?: Layout[]
    sm?: Layout[]
    xs?: Layout[]
    xxs?: Layout[]
  }

  export interface ResponsiveProps {
    className?: string
    style?: React.CSSProperties
    layouts: Layouts
    breakpoints?: { [key: string]: number }
    cols?: { [key: string]: number }
    rowHeight?: number
    onLayoutChange?: (layout: Layout[], layouts: Layouts) => void
    onBreakpointChange?: (breakpoint: string, cols: number) => void
    draggableHandle?: string
    children?: React.ReactNode
  }

  export class Responsive extends React.Component<ResponsiveProps> {}
  export function WidthProvider(component: typeof Responsive): typeof Responsive
}
