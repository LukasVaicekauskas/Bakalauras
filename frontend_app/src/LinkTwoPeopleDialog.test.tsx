import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import * as api from './api'
import { LinkTwoPeopleDialog } from './LinkTwoPeopleDialog'
import type { Person, Relationship } from './types'
import { RelSpouse } from './types'

vi.mock('./api', async (importOriginal) => {
  const actual = await importOriginal<typeof import('./api')>()
  return {
    ...actual,
    links: {
      ...actual.links,
      spouse: vi.fn(() => Promise.resolve()),
      sibling: vi.fn(() => Promise.resolve()),
      motherChild: vi.fn(() => Promise.resolve()),
      fatherChild: vi.fn(() => Promise.resolve()),
    },
  }
})

const RelParentChild = 0

function p(id: string, given: string, family: string): Person {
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

function dialogSurface() {
  const dialog = screen.getByRole('dialog')
  return within(dialog)
}

function cousinGraph(): Relationship[] {
  return [
    { id: '1', source_person_id: 'gp', target_person_id: 'p1', type: RelParentChild },
    { id: '2', source_person_id: 'gp', target_person_id: 'p2', type: RelParentChild },
    { id: '3', source_person_id: 'p1', target_person_id: 'c1', type: RelParentChild },
    { id: '4', source_person_id: 'p2', target_person_id: 'c2', type: RelParentChild },
  ]
}

describe('LinkTwoPeopleDialog', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('renders nothing when closed', () => {
    const { container } = render(
      <LinkTwoPeopleDialog
        treeId="t1"
        open={false}
        a={p('a', 'A', 'X')}
        b={p('b', 'B', 'Y')}
        relationships={[]}
        onClose={vi.fn()}
        onDone={vi.fn()}
        onError={vi.fn()}
      />,
    )
    expect(container.firstChild).toBeNull()
  })

  it('blocks spouse link when validation fails and does not call API', async () => {
    const onError = vi.fn()
    render(
      <LinkTwoPeopleDialog
        treeId="t1"
        open
        a={p('c1', 'C', 'One')}
        b={p('c2', 'C', 'Two')}
        relationships={cousinGraph()}
        onClose={vi.fn()}
        onDone={vi.fn()}
        onError={onError}
      />,
    )
    fireEvent.click(dialogSurface().getByRole('button', { name: /Sutuoktiniai \/ partneriai/i }))
    expect(api.links.spouse).not.toHaveBeenCalled()
    expect(onError.mock.calls[0]?.[0]).toContain('Pusbroliai')
  })

  it('calls spouse API and closes on success', async () => {
    const onDone = vi.fn().mockResolvedValue(undefined)
    const onClose = vi.fn()
    const onError = vi.fn()
    render(
      <LinkTwoPeopleDialog
        treeId="tree-x"
        open
        a={p('a', 'Ann', 'Smith')}
        b={p('b', 'Bob', 'Jones')}
        relationships={[]}
        onClose={onClose}
        onDone={onDone}
        onError={onError}
      />,
    )
    fireEvent.click(dialogSurface().getByRole('button', { name: /Sutuoktiniai \/ partneriai/i }))
    await waitFor(() => {
      expect(api.links.spouse).toHaveBeenCalledWith('tree-x', 'a', 'b')
      expect(onDone).toHaveBeenCalled()
      expect(onClose).toHaveBeenCalled()
    })
    const errorMessages = onError.mock.calls.map((c) => c[0]).filter((m) => m != null)
    expect(errorMessages).toEqual([])
  })

  it('invokes onError when API rejects', async () => {
    vi.mocked(api.links.sibling).mockRejectedValueOnce(new Error('server down'))
    const onError = vi.fn()
    render(
      <LinkTwoPeopleDialog
        treeId="t1"
        open
        a={p('a', 'A', 'X')}
        b={p('b', 'B', 'Y')}
        relationships={[
          { id: 'pc', source_person_id: 'dad', target_person_id: 'a', type: RelParentChild },
          { id: 'pc2', source_person_id: 'dad', target_person_id: 'b', type: RelParentChild },
        ]}
        onClose={vi.fn()}
        onDone={vi.fn().mockResolvedValue(undefined)}
        onError={onError}
      />,
    )
    fireEvent.click(dialogSurface().getByRole('button', { name: /^Broliai \/ seserys$/i }))
    await waitFor(() => {
      expect(onError).toHaveBeenCalledWith('server down')
    })
  })

  it('Ann is mother of Bob calls motherChild(a, b)', async () => {
    const onDone = vi.fn().mockResolvedValue(undefined)
    render(
      <LinkTwoPeopleDialog
        treeId="tid"
        open
        a={p('a', 'Ann', 'Smith')}
        b={p('b', 'Bob', 'Jones')}
        relationships={[]}
        onClose={vi.fn()}
        onDone={onDone}
        onError={vi.fn()}
      />,
    )
    fireEvent.click(dialogSurface().getByRole('button', { name: /Ann Smith – Bob Jones motina/ }))
    await waitFor(() => {
      expect(api.links.motherChild).toHaveBeenCalledWith('tid', 'a', 'b')
    })
  })

  it('Bob is mother of Ann calls motherChild(b, a)', async () => {
    const onDone = vi.fn().mockResolvedValue(undefined)
    render(
      <LinkTwoPeopleDialog
        treeId="tid"
        open
        a={p('a', 'Ann', 'Smith')}
        b={p('b', 'Bob', 'Jones')}
        relationships={[]}
        onClose={vi.fn()}
        onDone={onDone}
        onError={vi.fn()}
      />,
    )
    fireEvent.click(dialogSurface().getByRole('button', { name: /Bob Jones – Ann Smith motina/ }))
    await waitFor(() => {
      expect(api.links.motherChild).toHaveBeenCalledWith('tid', 'b', 'a')
    })
  })

  it('Ann is father of Bob calls fatherChild(a, b)', async () => {
    const onDone = vi.fn().mockResolvedValue(undefined)
    render(
      <LinkTwoPeopleDialog
        treeId="tid"
        open
        a={p('a', 'Ann', 'Smith')}
        b={p('b', 'Bob', 'Jones')}
        relationships={[]}
        onClose={vi.fn()}
        onDone={onDone}
        onError={vi.fn()}
      />,
    )
    fireEvent.click(dialogSurface().getByRole('button', { name: /Ann Smith – Bob Jones tėvas/ }))
    await waitFor(() => {
      expect(api.links.fatherChild).toHaveBeenCalledWith('tid', 'a', 'b')
    })
  })

  it('Atšaukti only closes', () => {
    const onClose = vi.fn()
    render(
      <LinkTwoPeopleDialog
        treeId="t1"
        open
        a={p('a', 'A', 'X')}
        b={p('b', 'B', 'Y')}
        relationships={[{ id: 's', source_person_id: 'a', target_person_id: 'b', type: RelSpouse }]}
        onClose={onClose}
        onDone={vi.fn()}
        onError={vi.fn()}
      />,
    )
    fireEvent.click(dialogSurface().getByRole('button', { name: 'Atšaukti' }))
    expect(onClose).toHaveBeenCalled()
    expect(api.links.spouse).not.toHaveBeenCalled()
  })
})
