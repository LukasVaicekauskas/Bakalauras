import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { GraphQuickLinkProvider, useGraphQuickLink } from './GraphQuickLinkContext'

function Consumer() {
  const { pendingFromId, startLinkFrom, cancelPending } = useGraphQuickLink()
  return (
    <div>
      <span data-testid="pending">{pendingFromId ?? 'none'}</span>
      <button type="button" onClick={() => startLinkFrom('p1')}>
        start
      </button>
      <button type="button" onClick={() => cancelPending()}>
        cancel
      </button>
    </div>
  )
}

describe('GraphQuickLinkProvider', () => {
  it('throws when useGraphQuickLink is used outside provider', () => {
    const errSpy = vi.spyOn(console, 'error').mockImplementation(() => {})
    expect(() => render(<Consumer />)).toThrow(/useGraphQuickLink must be used within GraphQuickLinkProvider/)
    errSpy.mockRestore()
  })

  it('exposes start and cancel through context', () => {
    const startLinkFrom = vi.fn()
    const cancelPending = vi.fn()
    render(
      <GraphQuickLinkProvider value={{ pendingFromId: null, startLinkFrom, cancelPending }}>
        <Consumer />
      </GraphQuickLinkProvider>,
    )
    fireEvent.click(screen.getByRole('button', { name: 'start' }))
    expect(startLinkFrom).toHaveBeenCalledWith('p1')
    fireEvent.click(screen.getByRole('button', { name: 'cancel' }))
    expect(cancelPending).toHaveBeenCalled()
  })
})
