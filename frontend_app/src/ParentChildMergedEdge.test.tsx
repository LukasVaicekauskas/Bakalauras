import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { EdgeProps } from '@xyflow/react'
import { ParentChildMergedEdge } from './ParentChildMergedEdge'

const mockUseInternalNode = vi.hoisted(() => vi.fn())

vi.mock('@xyflow/react', async () => {
  const React = await import('react')
  return {
    Position: { Bottom: 'bottom' },
    useInternalNode: mockUseInternalNode,
    BaseEdge: ({ id, path, markerEnd }: { id: string; path: string; markerEnd?: string }) =>
      React.createElement('path', {
        'data-testid': 'edge',
        'data-id': id,
        'data-marker-end': markerEnd ?? '',
        'data-path': path,
      }),
  }
})

type NodeLike = {
  id: string
  internals: {
    positionAbsolute: { x: number; y: number }
    handleBounds?: {
      source?: Array<{
        id?: string
        position?: string
        x: number
        y: number
        width: number
        height: number
      }>
    }
  }
  measured: { width?: number; height?: number }
}

type SourceHandles = NonNullable<NonNullable<NodeLike['internals']['handleBounds']>['source']>

function node(
  id: string,
  x: number,
  y: number,
  sourceHandles?: SourceHandles,
  measured: NodeLike['measured'] = {},
): NodeLike {
  return {
    id,
    internals: {
      positionAbsolute: { x, y },
      handleBounds: sourceHandles ? { source: sourceHandles } : undefined,
    },
    measured,
  }
}

function renderEdge(props: Partial<EdgeProps> = {}) {
  render(
    <svg>
      <ParentChildMergedEdge
        id="edge-1"
        source="p1"
        target="c1"
        sourceX={10}
        sourceY={20}
        targetX={100}
        targetY={120}
        selected={false}
        animated={false}
        markerEnd="arrow"
        {...props}
        sourcePosition={'bottom' as EdgeProps['sourcePosition']}
        targetPosition={'bottom' as EdgeProps['targetPosition']}
      />
    </svg>,
  )
  return screen.getByTestId('edge').getAttribute('data-path') ?? ''
}

describe('ParentChildMergedEdge', () => {
  it('draws a simple dogleg path when there is no co-parent', () => {
    mockUseInternalNode.mockReturnValue(null)

    const path = renderEdge({})

    expect(path).toBe('M 10 20 L 10 62 L 100 62 L 100 120')
    expect(screen.getByTestId('edge').getAttribute('data-marker-end')).toBe('arrow')
  })

  it('uses bottom handle anchors and a shared trunk when a co-parent exists', () => {
    const sourceNode = node('p1', 100, 50, [
      { position: 'bottom', x: 10, y: 20, width: 20, height: 10 },
    ])
    const coParentNode = node('p2', 300, 70, [
      { id: 'bottom', x: 20, y: 30, width: 10, height: 10 },
    ])
    mockUseInternalNode.mockImplementation((id: string) => (id === 'p1' ? sourceNode : coParentNode))

    const path = renderEdge({ data: { coParentId: 'p2' }, targetX: 400, targetY: 200 })

    expect(path).toContain('M 120 75 L 120 119 L 325 119')
    expect(path).toContain('M 325 105 L 325 119')
    expect(path).toContain('M 222.5 119 L 222.5 153.01999999999998')
    expect(path).toContain('L 400 153.01999999999998 L 400 200')
  })

  it('falls back to measured box center when co-parent handle bounds are missing', () => {
    const sourceNode = node('p1', 0, 0)
    const coParentNode = node('p2', 10, 20, undefined, { width: 160, height: 90 })
    mockUseInternalNode.mockImplementation((id: string) => (id === 'p1' ? sourceNode : coParentNode))

    const path = renderEdge({
      data: { coParentId: 'p2' },
      sourceX: 5,
      sourceY: 5,
      targetX: 100,
      targetY: 200,
    })

    expect(path).toContain('M 90 110 L 90 124')
    expect(path).toContain('M 47.5 124 L 47.5 155.92 L 100 155.92 L 100 200')
  })
})
