import { render, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { FitViewOnChange } from './FitViewOnChange'

const fitView = vi.fn()

vi.mock('@xyflow/react', () => ({
  useReactFlow: () => ({ fitView }),
}))

describe('FitViewOnChange', () => {
  it('calls fitView when tick changes (after layout effects)', async () => {
    fitView.mockClear()
    const { rerender } = render(<FitViewOnChange tick="a" />)
    await waitFor(() => expect(fitView).toHaveBeenCalled())
    const afterFirst = fitView.mock.calls.length
    expect(afterFirst).toBeGreaterThanOrEqual(1)

    rerender(<FitViewOnChange tick="b" />)
    await waitFor(() => expect(fitView.mock.calls.length).toBeGreaterThan(afterFirst))
  })
})
