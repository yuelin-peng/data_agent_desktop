import { describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import PrivilegeWarning from './PrivilegeWarning'

describe('PrivilegeWarning', () => {
  it('renders nothing when not visible', () => {
    const { container } = render(
      <PrivilegeWarning isVisible={false} />
    )
    expect(container.firstChild).toBeNull()
  })

  it('renders warning when visible', () => {
    render(<PrivilegeWarning isVisible={true} />)
    expect(screen.getByTestId('privilege-warning')).toBeInTheDocument()
    expect(screen.getByText('Elevated Privileges Detected')).toBeInTheDocument()
  })

  it('displays elevated permissions list', () => {
    const perms = ['SUPER', 'FILE', 'SHUTDOWN']
    render(<PrivilegeWarning isVisible={true} elevatedPerms={perms} />)

    const permItems = screen.getAllByTestId('elevated-perm')
    expect(permItems).toHaveLength(3)
    expect(permItems[0]).toHaveTextContent('SUPER')
    expect(permItems[1]).toHaveTextContent('FILE')
    expect(permItems[2]).toHaveTextContent('SHUTDOWN')
  })

  it('does not show permission list when empty', () => {
    render(<PrivilegeWarning isVisible={true} elevatedPerms={[]} />)
    expect(screen.queryAllByTestId('elevated-perm')).toHaveLength(0)
  })

  it('calls onDismiss when dismiss button clicked', () => {
    const handleDismiss = vi.fn()
    render(
      <PrivilegeWarning isVisible={true} onDismiss={handleDismiss} />
    )

    const dismissBtn = screen.getByTestId('dismiss-warning')
    fireEvent.click(dismissBtn)
    expect(handleDismiss).toHaveBeenCalledTimes(1)
  })

  it('does not show dismiss button when onDismiss not provided', () => {
    render(<PrivilegeWarning isVisible={true} />)
    expect(screen.queryByTestId('dismiss-warning')).not.toBeInTheDocument()
  })

  it('renders security recommendation text', () => {
    render(<PrivilegeWarning isVisible={true} />)
    expect(
      screen.getByText(/consider using a restricted read-only account/i)
    ).toBeInTheDocument()
  })
})
