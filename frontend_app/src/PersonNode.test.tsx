import { fireEvent, render, screen, within } from '@testing-library/react'
import type { NodeProps } from '@xyflow/react'
import { describe, expect, it, vi } from 'vitest'
import { GraphQuickLinkProvider } from './GraphQuickLinkContext'
import { PersonNode } from './PersonNode'
import type { Person } from './types'

vi.mock('@xyflow/react', async () => {
  const React = await import('react')
  return {
    Handle: () => React.createElement('span', { 'data-testid': 'flow-handle' }),
    Position: { Top: 'top', Right: 'right', Left: 'left', Bottom: 'bottom' },
  }
})

function person(partial: Partial<Person> & Pick<Person, 'id'>): Person {
  return {
    given_name: 'G',
    family_name: 'F',
    gender: 0,
    birth_date: null,
    death_date: null,
    notes: '',
    photo_path: '',
    ...partial,
  }
}

function renderNode(data: { label: string; person: Person }, selected: boolean, ctx: { pendingFromId: string | null; startLinkFrom: ReturnType<typeof vi.fn> }) {
  const props = {
    id: data.person.id,
    type: 'person',
    selected,
    data,
    dragging: false,
    zIndex: 0,
    isConnectable: true,
    positionAbsoluteX: 0,
    positionAbsoluteY: 0,
  } as unknown as NodeProps
  return render(
    <GraphQuickLinkProvider
      value={{
        pendingFromId: ctx.pendingFromId,
        startLinkFrom: ctx.startLinkFrom,
        cancelPending: vi.fn(),
      }}
    >
      <PersonNode {...props} />
    </GraphQuickLinkProvider>,
  )
}

describe('PersonNode', () => {
  it('shows initials from given and family name', () => {
    const { container } = renderNode(
      { label: 'Ann Bee', person: person({ id: '1', given_name: 'Ann', family_name: 'Bee' }) },
      false,
      { pendingFromId: null, startLinkFrom: vi.fn() },
    )
    const avatar = container.querySelector('.bg-gradient-to-br')
    expect(avatar).not.toBeNull()
    expect(within(avatar as HTMLElement).getByText('AB')).toBeTruthy()
  })

  it('falls back to first two letters of label for initials', () => {
    const { container } = renderNode(
      { label: 'Qwerty', person: person({ id: 'z', given_name: '', family_name: '' }) },
      false,
      {
        pendingFromId: null,
        startLinkFrom: vi.fn(),
      },
    )
    const avatar = container.querySelector('.bg-gradient-to-br')
    expect(within(avatar as HTMLElement).getByText('QW')).toBeTruthy()
  })

  it('renders remote photo when photo_path is an API URL', () => {
    renderNode(
      {
        label: 'P',
        person: person({ id: '1', photo_path: '/api/trees/t1/media/x' }),
      },
      false,
      { pendingFromId: null, startLinkFrom: vi.fn() },
    )
    const img = document.querySelector('img')
    expect(img).not.toBeNull()
    expect(img?.getAttribute('src')).toBe('/api/trees/t1/media/x')
  })

  it('calls startLinkFrom when link button is pressed', () => {
    const startLinkFrom = vi.fn()
    renderNode({ label: 'Ann', person: person({ id: 'pid-9', given_name: 'Ann', family_name: 'X' }) }, false, {
      pendingFromId: null,
      startLinkFrom,
    })
    fireEvent.click(screen.getAllByRole('button', { name: 'Pradėti susiejimą nuo šio asmens' })[0]!)
    expect(startLinkFrom).toHaveBeenCalledWith('pid-9')
  })

  it('applies pending ring class when this node is the link source', () => {
    const { container } = renderNode(
      { label: 'Ann', person: person({ id: 'same', given_name: 'Ann', family_name: 'X' }) },
      false,
      { pendingFromId: 'same', startLinkFrom: vi.fn() },
    )
    const wrap = container.querySelector('.ring-amber-400')
    expect(wrap).not.toBeNull()
  })
})
