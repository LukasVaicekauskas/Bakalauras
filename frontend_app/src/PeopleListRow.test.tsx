import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { GraphQuickLinkProvider } from './GraphQuickLinkContext'
import { PeopleListRow } from './PeopleListRow'
import type { Person } from './types'

function person(id: string, given: string, family: string): Person {
  return {
    id,
    given_name: given,
    family_name: family,
    gender: 0,
    birth_date: null,
    death_date: null,
    notes: '',
    photo_path: '',
  }
}

function renderRow(props: { person: Person; selected: boolean; onSelect: () => void; ctx: { pendingFromId: string | null; startLinkFrom: ReturnType<typeof vi.fn> } }) {
  return render(
    <GraphQuickLinkProvider
      value={{
        pendingFromId: props.ctx.pendingFromId,
        startLinkFrom: props.ctx.startLinkFrom,
        cancelPending: vi.fn(),
      }}
    >
      <ul>
        <PeopleListRow person={props.person} selected={props.selected} onSelect={props.onSelect} />
      </ul>
    </GraphQuickLinkProvider>,
  )
}

describe('PeopleListRow', () => {
  it('calls onSelect when the name row is clicked', () => {
    const onSelect = vi.fn()
    renderRow({
      person: person('1', 'Ann', 'Bee'),
      selected: false,
      onSelect,
      ctx: { pendingFromId: null, startLinkFrom: vi.fn() },
    })
    fireEvent.click(screen.getByRole('button', { name: /^Ann Bee$/ }))
    expect(onSelect).toHaveBeenCalled()
  })

  it('applies selected styles when selected', () => {
    const { container } = renderRow({
      person: person('1', 'Ann', 'Bee'),
      selected: true,
      onSelect: vi.fn(),
      ctx: { pendingFromId: null, startLinkFrom: vi.fn() },
    })
    expect(container.querySelector('.border-emerald-300')).not.toBeNull()
  })

  it('starts linking from the + control', () => {
    const startLinkFrom = vi.fn()
    renderRow({
      person: person('p9', 'X', 'Y'),
      selected: false,
      onSelect: vi.fn(),
      ctx: { pendingFromId: null, startLinkFrom },
    })
    fireEvent.click(screen.getByRole('button', { name: /Susieti X Y su kitu asmeniu/ }))
    expect(startLinkFrom).toHaveBeenCalledWith('p9')
  })
})
