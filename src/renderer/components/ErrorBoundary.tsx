import { Component, ErrorInfo, ReactNode } from 'react'
import { Button } from '../components/ui/Button'

interface Props {
  children: ReactNode
}

interface State {
  hasError: boolean
  error: Error | null
}

export class ErrorBoundary extends Component<Props, State> {
  constructor(props: Props) {
    super(props)
    this.state = { hasError: false, error: null }
  }

  static getDerivedStateFromError(error: Error): State {
    return { hasError: true, error }
  }

  componentDidCatch(error: Error, errorInfo: ErrorInfo): void {
    console.error('Renderer error:', error, errorInfo)
  }

  handleReload = (): void => {
    window.location.reload()
  }

  render(): ReactNode {
    if (this.state.hasError) {
      return (
        <div className="flex h-screen flex-col items-center justify-center bg-white p-8">
          <h1 className="mb-4 text-2xl font-bold text-red-600">Something went wrong</h1>
          <p className="mb-6 max-w-md text-center text-slate-600">
            {this.state.error?.message || 'An unexpected error occurred'}
          </p>
          <Button onClick={this.handleReload}>Reload App</Button>
        </div>
      )
    }

    return this.props.children
  }
}
