import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { ReactFlowProvider } from '@xyflow/react'
import React from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Attachment, FamilyTree, GedcomImportStats, PersonContext, PersonEvent, User } from './api'
import type { Person, Relationship } from './types'

type CreatePersonEventFn = (
  treeId: string,
  personId: string,
  body: { event_type: string; date_text?: string; place?: string; notes?: string },
) => Promise<PersonEvent>

type PatchEventFn = (
  treeId: string,
  eventId: string,
  body: Partial<{ event_type: string; date_text: string; place: string; notes: string }>,
) => Promise<PersonEvent>

const mockApi = vi.hoisted(() => {
  const links = {
    spouse: vi.fn(() => Promise.resolve()),
    sibling: vi.fn(() => Promise.resolve()),
    motherChild: vi.fn(() => Promise.resolve()),
    fatherChild: vi.fn(() => Promise.resolve()),
    unlinkSpouse: vi.fn(() => Promise.resolve()),
    unlinkSibling: vi.fn(() => Promise.resolve()),
    unlinkParentChild: vi.fn(() => Promise.resolve()),
    unlinkMother: vi.fn(() => Promise.resolve()),
    unlinkFather: vi.fn(() => Promise.resolve()),
  }
  return {
    fetchMe: vi.fn(async (): Promise<User | null> => null),
    register: vi.fn(),
    login: vi.fn(),
    logout: vi.fn(() => Promise.resolve()),
    fetchTrees: vi.fn(async (): Promise<FamilyTree[]> => []),
    createTree: vi.fn(),
    patchTree: vi.fn(() => Promise.resolve()),
    deleteTree: vi.fn(() => Promise.resolve()),
    fetchPeople: vi.fn(async (): Promise<Person[]> => []),
    fetchPerson: vi.fn(),
    fetchRelationships: vi.fn(async (): Promise<Relationship[]> => []),
    createPerson: vi.fn(),
    patchPerson: vi.fn(),
    deletePerson: vi.fn(() => Promise.resolve()),
    fetchPersonContext: vi.fn(async (): Promise<PersonContext> => ({
      parents: [],
      children: [],
      spouses: [],
      siblings: [],
    })),
    exportGedcom: vi.fn(() => Promise.resolve()),
    importGedcom: vi.fn(async (): Promise<GedcomImportStats> => ({
      people_created: 0,
      events_created: 0,
      family_events_created: 0,
      families_seen: 0,
      spouse_links: 0,
      parent_links: 0,
      skipped_spouse: 0,
      skipped_parent: 0,
    })),
    listAttachments: vi.fn(async (): Promise<Attachment[]> => []),
    uploadAttachment: vi.fn(async () => ({
      id: 'att-new',
      person_id: 'p1',
      original_name: 'upload.png',
      mime_type: 'image/png',
      description: 'Profile photo',
      created_at: 'now',
      url: '/api/trees/t1/attachments/att-new/file',
    })),
    deleteAttachment: vi.fn(() => Promise.resolve()),
    listPersonEvents: vi.fn(async (): Promise<PersonEvent[]> => []),
    createPersonEvent: vi.fn<CreatePersonEventFn>(async (_treeId, personId, body) => ({
      id: 'event-new',
      person_id: personId,
      event_type: body.event_type,
      date_text: body.date_text ?? '',
      place: body.place ?? '',
      notes: body.notes ?? '',
      created_at: 'now',
    })),
    patchEvent: vi.fn<PatchEventFn>(async (_treeId, eventId, body) => ({
      id: eventId,
      person_id: 'p1',
      event_type: body.event_type ?? 'BIRT',
      date_text: body.date_text ?? '1990-01-02',
      place: body.place ?? '',
      notes: body.notes ?? '',
      created_at: 'now',
    })),
    deleteEvent: vi.fn(() => Promise.resolve()),
    unlinkAnyParentChild: vi.fn(() => Promise.resolve()),
    links,
  }
})

vi.mock('./api', () => mockApi)

vi.mock('@xyflow/react', async (importOriginal) => {
  const mod = await importOriginal<typeof import('@xyflow/react')>()
  const MockReactFlow = ({ children }: { children?: React.ReactNode }) =>
    React.createElement('div', { 'data-testid': 'react-flow-mock' }, children)
  return { ...mod, ReactFlow: MockReactFlow }
})

async function renderApp() {
  const { default: App } = await import('./App')
  return render(
    <ReactFlowProvider>
      <App />
    </ReactFlowProvider>,
  )
}

function newPerson(id: string): Person {
  return {
    id,
    given_name: 'Naujas',
    family_name: 'Asmuo',
    gender: 0,
    birth_date: null,
    death_date: null,
    notes: '',
    photo_path: '',
  }
}

function person(partial: Partial<Person> & Pick<Person, 'id'>): Person {
  return {
    given_name: 'Ann',
    family_name: 'Smith',
    gender: 2,
    birth_date: null,
    death_date: null,
    notes: '',
    photo_path: '',
    ...partial,
  }
}

function testPeople(): Person[] {
  return [
    person({
      id: 'p1',
      given_name: 'Ann',
      family_name: 'Smith',
      gender: 2,
      birth_date: '1990-01-01T00:00:00Z',
      notes: 'likes archives',
      photo_path: '/api/trees/t1/attachments/photo/file',
    }),
    person({ id: 'mom', given_name: 'Mary', family_name: 'Smith', gender: 2 }),
    person({ id: 'dad', given_name: 'John', family_name: 'Smith', gender: 1 }),
    person({ id: 'kid', given_name: 'Kid', family_name: 'Smith', gender: 0 }),
    person({ id: 'spouse', given_name: 'Bob', family_name: 'Jones', gender: 1 }),
    person({ id: 'sib', given_name: 'Sue', family_name: 'Smith', gender: 2 }),
  ]
}

function editorContext(people: Person[]) {
  const byId = new Map(people.map((p) => [p.id, p]))
  return {
    parents: [byId.get('mom')!, byId.get('dad')!],
    mother: byId.get('mom')!,
    father: byId.get('dad')!,
    children: [byId.get('kid')!],
    spouses: [byId.get('spouse')!],
    siblings: [byId.get('sib')!],
  }
}

describe('App', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockApi.fetchMe.mockImplementation(async (): Promise<User | null> => null)
    mockApi.fetchTrees.mockImplementation(async (): Promise<FamilyTree[]> => [])
    mockApi.fetchPeople.mockImplementation(async (): Promise<Person[]> => [])
    mockApi.fetchRelationships.mockImplementation(async (): Promise<Relationship[]> => [])
    mockApi.logout.mockImplementation(() => Promise.resolve())
    mockApi.deleteTree.mockImplementation(() => Promise.resolve())
    mockApi.patchTree.mockImplementation(() => Promise.resolve())
    mockApi.listAttachments.mockImplementation(() => Promise.resolve([]))
    mockApi.listPersonEvents.mockImplementation(() => Promise.resolve([]))
    mockApi.fetchPersonContext.mockImplementation(async () => ({
      parents: [],
      children: [],
      spouses: [],
      siblings: [],
    }))
    mockApi.patchPerson.mockImplementation(async (_treeId, _id, patch) => person({ id: 'p1', ...patch }))
    mockApi.createPersonEvent.mockImplementation(async (_treeId, personId, body) => ({
      id: 'event-new',
      person_id: personId,
      event_type: body.event_type,
      date_text: body.date_text ?? '',
      place: body.place ?? '',
      notes: body.notes ?? '',
      created_at: 'now',
    }))
    mockApi.patchEvent.mockImplementation(async (_treeId, eventId, body) => ({
      id: eventId,
      person_id: 'p1',
      event_type: body.event_type ?? 'BIRT',
      date_text: body.date_text ?? '',
      place: body.place ?? '',
      notes: body.notes ?? '',
      created_at: 'now',
    }))
    mockApi.importGedcom.mockImplementation(async () => ({
      people_created: 1,
      events_created: 0,
      family_events_created: 0,
      families_seen: 0,
      spouse_links: 0,
      parent_links: 0,
      skipped_spouse: 0,
      skipped_parent: 0,
    }))
    mockApi.links.spouse.mockImplementation(() => Promise.resolve())
    mockApi.links.sibling.mockImplementation(() => Promise.resolve())
    mockApi.links.motherChild.mockImplementation(() => Promise.resolve())
    mockApi.links.fatherChild.mockImplementation(() => Promise.resolve())
  })

  it('shows auth screen when not logged in', async () => {
    mockApi.fetchMe.mockResolvedValue(null)
    await renderApp()
    await waitFor(() => {
      expect(screen.getByRole('heading', { name: 'Šeimos medžio kūrimas' })).toBeTruthy()
    })
    expect(screen.queryByText('Įkeliama…')).toBeNull()
  })

  it('shows auth screen when fetchMe fails (e.g. API unreachable)', async () => {
    mockApi.fetchMe.mockRejectedValue(new Error('Network Error'))
    await renderApp()
    await waitFor(() => {
      expect(screen.getByRole('heading', { name: 'Šeimos medžio kūrimas' })).toBeTruthy()
    })
    expect(screen.queryByText('Įkeliama…')).toBeNull()
  })

  it('successful login shows the tree picker', async () => {
    mockApi.fetchMe.mockResolvedValue(null)
    mockApi.login.mockResolvedValue({ id: 'u1', username: 'alice' })
    await renderApp()
    await waitFor(() => expect(screen.getByRole('heading', { name: 'Šeimos medžio kūrimas' })).toBeTruthy())

    fireEvent.change(screen.getByLabelText('Vartotojo vardas'), { target: { value: 'alice' } })
    fireEvent.change(screen.getByLabelText(/Slaptažodis \(mažiausiai 8 simboliai\)/i), { target: { value: 'password123' } })
    fireEvent.click(screen.getByRole('button', { name: 'Prisijungti' }))

    await waitFor(() => {
      expect(screen.getByRole('heading', { name: 'Jūsų šeimos medžiai' })).toBeTruthy()
    })
    expect(mockApi.login).toHaveBeenCalledWith('alice', 'password123')
    expect(mockApi.fetchTrees).toHaveBeenCalled()
  })

  it('shows login error when sign-in fails', async () => {
    mockApi.fetchMe.mockResolvedValue(null)
    mockApi.login.mockRejectedValue(new Error('neteisingas vartotojo vardas arba slaptažodis'))
    await renderApp()
    await waitFor(() => expect(screen.getByRole('heading', { name: 'Šeimos medžio kūrimas' })).toBeTruthy())

    fireEvent.change(screen.getByLabelText('Vartotojo vardas'), { target: { value: 'bob' } })
    fireEvent.change(screen.getByLabelText(/Slaptažodis \(mažiausiai 8 simboliai\)/i), { target: { value: 'wrong' } })
    fireEvent.click(screen.getByRole('button', { name: 'Prisijungti' }))

    await waitFor(() => {
      expect(screen.getByText('neteisingas vartotojo vardas arba slaptažodis')).toBeTruthy()
    })
  })

  it('keeps registration local when repeated passwords do not match', async () => {
    mockApi.fetchMe.mockResolvedValue(null)
    await renderApp()
    await waitFor(() => expect(screen.getByRole('heading', { name: 'Šeimos medžio kūrimas' })).toBeTruthy())

    fireEvent.click(screen.getByRole('button', { name: 'Neturite paskyros? Registruotis' }))
    fireEvent.change(screen.getByLabelText('Vartotojo vardas'), { target: { value: 'new-user' } })
    fireEvent.change(screen.getByLabelText(/Slaptažodis \(mažiausiai 8 simboliai\)/i), {
      target: { value: 'password123' },
    })
    fireEvent.change(screen.getByLabelText('Pakartokite slaptažodį'), { target: { value: 'password456' } })
    fireEvent.click(screen.getByRole('button', { name: 'Registruotis' }))

    expect(await screen.findByText('Slaptažodžiai nesutampa.')).toBeTruthy()
    expect(mockApi.register).not.toHaveBeenCalled()
  })

  it('successful registration shows the tree picker', async () => {
    mockApi.fetchMe.mockResolvedValue(null)
    mockApi.register.mockResolvedValue({ id: 'u2', username: 'new-user' })
    await renderApp()
    await waitFor(() => expect(screen.getByRole('heading', { name: 'Šeimos medžio kūrimas' })).toBeTruthy())

    fireEvent.click(screen.getByRole('button', { name: 'Neturite paskyros? Registruotis' }))
    fireEvent.change(screen.getByLabelText('Vartotojo vardas'), { target: { value: ' new-user ' } })
    fireEvent.change(screen.getByLabelText(/Slaptažodis \(mažiausiai 8 simboliai\)/i), {
      target: { value: 'password123' },
    })
    fireEvent.change(screen.getByLabelText('Pakartokite slaptažodį'), { target: { value: 'password123' } })
    fireEvent.click(screen.getByRole('button', { name: 'Registruotis' }))

    await waitFor(() => {
      expect(screen.getByRole('heading', { name: 'Jūsų šeimos medžiai' })).toBeTruthy()
    })
    expect(mockApi.register).toHaveBeenCalledWith('new-user', 'password123', 'password123')
  })

  it('renames, deletes, and creates trees from the picker', async () => {
    const promptSpy = vi.spyOn(window, 'prompt').mockReturnValue(' Renamed tree ')
    const confirmSpy = vi.spyOn(window, 'confirm').mockReturnValue(true)
    mockApi.fetchMe.mockResolvedValue({ id: 'u1', username: 'pat' })
    mockApi.fetchTrees.mockResolvedValue([{ id: 't1', name: 'Main tree', created_at: '2020-01-01' }])
    mockApi.createTree.mockResolvedValue({ id: 'new1', name: 'Fresh tree', created_at: '2020-02-01' })

    await renderApp()
    await screen.findByRole('heading', { name: 'Jūsų šeimos medžiai' })

    fireEvent.click(await screen.findByRole('button', { name: 'Pervadinti' }))
    await waitFor(() => {
      expect(mockApi.patchTree).toHaveBeenCalledWith('t1', 'Renamed tree')
    })
    expect(promptSpy).toHaveBeenCalledWith('Naujas medžio pavadinimas', 'Main tree')

    fireEvent.click(await screen.findByRole('button', { name: 'Ištrinti' }))
    await waitFor(() => {
      expect(mockApi.deleteTree).toHaveBeenCalledWith('t1')
    })
    expect(confirmSpy).toHaveBeenCalled()

    fireEvent.change(screen.getByPlaceholderText('Medžio pavadinimas'), { target: { value: ' Fresh tree ' } })
    fireEvent.click(screen.getByRole('button', { name: 'Sukurti ir atidaryti' }))

    await waitFor(() => {
      expect(mockApi.createTree).toHaveBeenCalledWith('Fresh tree')
      expect(screen.getByRole('button', { name: 'Keisti medį' })).toBeTruthy()
    })

    promptSpy.mockRestore()
    confirmSpy.mockRestore()
  })

  it('open tree, add person, switch tree and return to picker (single session)', async () => {
    const t = { timeout: 8000 }
    mockApi.fetchMe.mockResolvedValue({ id: 'u1', username: 'pat' })
    mockApi.fetchTrees.mockResolvedValue([
      { id: 't1', name: 'Main tree', created_at: '2020-01-01' },
      { id: 't2', name: 'Solo', created_at: '2020-01-02' },
    ])

    let people: Person[] = []
    mockApi.fetchPeople.mockImplementation(async () => people)
    mockApi.createPerson.mockImplementation(async () => {
      const p = newPerson('p1')
      people = [p]
      return p
    })
    mockApi.fetchPerson.mockImplementation(async (_tid, id) => people.find((x) => x.id === id) ?? newPerson(id))

    await renderApp()
    await screen.findByRole('heading', { name: 'Jūsų šeimos medžiai' }, t)
    const mainTreeBtn = await screen.findByRole('button', { name: /Main tree/i }, t)
    fireEvent.click(mainTreeBtn)

    const addPersonBtn = await screen.findByRole('button', { name: 'Pridėti asmenį' }, t)
    fireEvent.click(addPersonBtn)

    await screen.findByRole('button', { name: /^Naujas Asmuo$/ }, t)
    expect(mockApi.createPerson).toHaveBeenCalled()

    fireEvent.click(screen.getByRole('button', { name: 'Keisti medį' }))
    await screen.findByRole('heading', { name: 'Jūsų šeimos medžiai' }, t)
    const soloBtn = await screen.findByRole('button', { name: /Solo/i }, t)
    fireEvent.click(soloBtn)
    fireEvent.click(await screen.findByRole('button', { name: 'Keisti medį' }, t))
    await screen.findByRole('heading', { name: 'Jūsų šeimos medžiai' }, t)
  })

  it('exports, deletes the active tree, and logs out from the editor', async () => {
    const confirmSpy = vi.spyOn(window, 'confirm').mockReturnValue(true)
    mockApi.fetchMe.mockResolvedValue({ id: 'u1', username: 'pat' })
    mockApi.fetchTrees.mockResolvedValue([{ id: 't1', name: 'Main tree', created_at: '2020-01-01' }])

    await renderApp()
    await screen.findByRole('heading', { name: 'Jūsų šeimos medžiai' })
    fireEvent.click(await screen.findByRole('button', { name: /Main tree/i }))

    await screen.findByRole('button', { name: 'Eksportuoti GEDCOM' })
    fireEvent.click(screen.getByRole('button', { name: 'Eksportuoti GEDCOM' }))
    await waitFor(() => {
      expect(mockApi.exportGedcom).toHaveBeenCalledWith('t1')
      expect(screen.getByText('GEDCOM failas atsisiųstas.')).toBeTruthy()
    })

    fireEvent.click(screen.getByRole('button', { name: 'Ištrinti medį' }))
    await waitFor(() => {
      expect(mockApi.deleteTree).toHaveBeenCalledWith('t1')
      expect(screen.getByRole('heading', { name: 'Jūsų šeimos medžiai' })).toBeTruthy()
    })

    fireEvent.click(await screen.findByRole('button', { name: /Main tree/i }))
    await screen.findByRole('button', { name: 'Atsijungti' })
    fireEvent.click(screen.getByRole('button', { name: 'Atsijungti' }))

    await waitFor(() => {
      expect(mockApi.logout).toHaveBeenCalled()
      expect(screen.getByRole('heading', { name: 'Šeimos medžio kūrimas' })).toBeTruthy()
    })
    confirmSpy.mockRestore()
  })

  it('edits selected person details, media, events, and relationships', async () => {
    const confirmSpy = vi.spyOn(window, 'confirm').mockReturnValue(true)
    const people = testPeople()
    mockApi.fetchMe.mockResolvedValue({ id: 'u1', username: 'pat' })
    mockApi.fetchTrees.mockResolvedValue([{ id: 't1', name: 'Main tree', created_at: '2020-01-01' }])
    mockApi.fetchPeople.mockResolvedValue(people)
    mockApi.fetchPerson.mockImplementation(async (_treeId, id) => people.find((p) => p.id === id) ?? people[0]!)
    mockApi.fetchPersonContext.mockResolvedValue(editorContext(people))
    mockApi.listAttachments.mockResolvedValue([
      {
        id: 'att1',
        person_id: 'p1',
        original_name: 'scan.jpg',
        mime_type: 'image/jpeg',
        description: 'portrait',
        created_at: 'now',
        url: '/api/trees/t1/attachments/att1/file',
      },
      {
        id: 'att2',
        person_id: 'p1',
        original_name: 'certificate.pdf',
        mime_type: 'application/pdf',
        description: '',
        created_at: 'now',
        url: '/api/trees/t1/attachments/att2/file',
      },
    ])
    mockApi.listPersonEvents.mockResolvedValue([
      {
        id: 'ev1',
        person_id: 'p1',
        event_type: 'BIRT',
        date_text: '1990-01-01',
        place: 'Kaunas',
        notes: 'original',
        created_at: 'now',
      },
    ])

    await renderApp()
    await screen.findByRole('heading', { name: 'Jūsų šeimos medžiai' })
    fireEvent.click(await screen.findByRole('button', { name: /Main tree/i }))
    fireEvent.click(await screen.findByRole('button', { name: /^Ann Smith$/ }))
    await screen.findByRole('heading', { name: 'Asmuo' })

    fireEvent.change(screen.getByLabelText('Vardas'), { target: { value: 'Annie' } })
    fireEvent.change(screen.getByLabelText('Mirtis'), { target: { value: '1980-01-01' } })
    fireEvent.click(screen.getByRole('button', { name: 'Išsaugoti' }))
    expect(await screen.findByText('Mirties data negali būti ankstesnė už gimimo datą.')).toBeTruthy()

    fireEvent.change(screen.getByLabelText('Mirtis'), { target: { value: '2050-01-01' } })
    fireEvent.click(screen.getByRole('button', { name: 'Išsaugoti' }))
    await waitFor(() => {
      expect(mockApi.patchPerson).toHaveBeenCalledWith(
        't1',
        'p1',
        expect.objectContaining({ given_name: 'Annie', death_date: '2050-01-01T12:00:00.000Z' }),
      )
    })

    fireEvent.click(screen.getByRole('button', { name: 'Pašalinti nuotrauką' }))
    await waitFor(() => {
      expect(mockApi.patchPerson).toHaveBeenCalledWith('t1', 'p1', { photo_path: '' })
    })

    const scanItem = screen.getByText('scan.jpg').closest('li')
    if (!scanItem) throw new Error('scan attachment row not found')
    fireEvent.click(within(scanItem).getByRole('button', { name: 'Nustatyti profilio nuotrauką' }))
    await waitFor(() => {
      expect(mockApi.patchPerson).toHaveBeenCalledWith('t1', 'p1', {
        photo_path: '/api/trees/t1/attachments/att1/file',
      })
    })
    fireEvent.click(within(scanItem).getByRole('button', { name: 'Ištrinti' }))
    await waitFor(() => expect(mockApi.deleteAttachment).toHaveBeenCalledWith('t1', 'att1'))

    fireEvent.change(screen.getByLabelText('Tipas'), { target: { value: 'MARR' } })
    fireEvent.change(screen.getByLabelText('Data (nebūtina)'), { target: { value: '2015-06-01' } })
    fireEvent.change(screen.getByLabelText('Vieta (nebūtina)'), { target: { value: 'Vilnius' } })
    fireEvent.change(screen.getByLabelText('Pastabos (nebūtina)'), { target: { value: 'ceremony' } })
    expect(screen.getByText(/Taip pat pridėti tą pačią santuoką asmeniui/)).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Pridėti įvykį' }))
    await waitFor(() => {
      expect(mockApi.createPersonEvent).toHaveBeenCalledWith(
        't1',
        'p1',
        expect.objectContaining({ event_type: 'MARR', date_text: '2015-06-01' }),
      )
      expect(mockApi.createPersonEvent).toHaveBeenCalledWith(
        't1',
        'spouse',
        expect.objectContaining({ event_type: 'MARR', date_text: '2015-06-01' }),
      )
    })

    const eventItem = screen.getByText(/Gimimas · 1990-01-01/).closest('li')
    if (!eventItem) throw new Error('event row not found')
    fireEvent.click(within(eventItem).getByRole('button', { name: 'Redaguoti' }))
    fireEvent.change(screen.getByLabelText('Data (nebūtina)'), { target: { value: '1990-01-02' } })
    fireEvent.click(screen.getByRole('button', { name: 'Atnaujinti įvykį' }))
    await waitFor(() => {
      expect(mockApi.patchEvent).toHaveBeenCalledWith(
        't1',
        'ev1',
        expect.objectContaining({ date_text: '1990-01-02' }),
      )
    })
    fireEvent.click(within(eventItem).getByRole('button', { name: 'Ištrinti' }))
    await waitFor(() => expect(mockApi.deleteEvent).toHaveBeenCalledWith('t1', 'ev1'))

    fireEvent.change(screen.getByLabelText('Tėvas'), { target: { value: '' } })
    await waitFor(() => expect(mockApi.links.unlinkFather).toHaveBeenCalledWith('t1', 'dad', 'p1'))

    fireEvent.change(screen.getByLabelText('Pridėti vaiką'), { target: { value: 'kid' } })
    fireEvent.click(screen.getAllByRole('button', { name: 'Susieti' })[0]!)
    await waitFor(() => expect(mockApi.links.motherChild).toHaveBeenCalledWith('t1', 'p1', 'kid'))

    fireEvent.change(screen.getByLabelText('Pridėti sutuoktinį'), { target: { value: 'spouse' } })
    fireEvent.click(screen.getAllByRole('button', { name: 'Susieti' })[1]!)
    await waitFor(() => expect(mockApi.links.spouse).toHaveBeenCalledWith('t1', 'p1', 'spouse'))

    fireEvent.change(screen.getByLabelText('Pridėti brolį/seserį'), { target: { value: 'sib' } })
    fireEvent.click(screen.getAllByRole('button', { name: 'Susieti' })[2]!)
    await waitFor(() => expect(mockApi.links.sibling).toHaveBeenCalledWith('t1', 'p1', 'sib'))

    fireEvent.click(screen.getAllByRole('button', { name: 'Pašalinti' })[0]!)
    await waitFor(() => expect(mockApi.unlinkAnyParentChild).toHaveBeenCalledWith('t1', 'mom', 'p1'))

    confirmSpy.mockRestore()
  })

  it('opens the GEDCOM conflict dialog and imports into a new tree', async () => {
    const people = testPeople().slice(0, 1)
    mockApi.fetchMe.mockResolvedValue({ id: 'u1', username: 'pat' })
    mockApi.fetchTrees.mockResolvedValue([{ id: 't1', name: 'Main tree', created_at: '2020-01-01' }])
    mockApi.fetchPeople.mockResolvedValue(people)
    mockApi.fetchPerson.mockImplementation(async () => people[0]!)
    mockApi.createTree.mockResolvedValue({ id: 'imported', name: 'GED copy', created_at: '2020-02-01' })

    const view = await renderApp()
    await screen.findByRole('heading', { name: 'Jūsų šeimos medžiai' })
    fireEvent.click(await screen.findByRole('button', { name: /Main tree/i }))
    await screen.findByRole('button', { name: 'Importuoti GEDCOM' })

    const fileInput = view.container.querySelector('input[accept=".ged,.GED,text/plain"]')
    if (!(fileInput instanceof HTMLInputElement)) throw new Error('GEDCOM input not found')
    const file = new File(['0 HEAD\n0 TRLR\n'], 'family.ged', { type: 'text/plain' })
    fireEvent.change(fileInput, { target: { files: [file] } })

    const dialog = await screen.findByRole('dialog', { name: 'Importuoti GEDCOM į naują medį?' })
    fireEvent.change(within(dialog).getByLabelText('Medžio pavadinimas'), { target: { value: 'GED copy' } })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Sukurti medį ir importuoti' }))

    await waitFor(() => {
      expect(mockApi.createTree).toHaveBeenCalledWith('GED copy')
      expect(mockApi.importGedcom).toHaveBeenCalledWith('imported', file)
      expect(screen.queryByRole('dialog', { name: 'Importuoti GEDCOM į naują medį?' })).toBeNull()
    })
  })

  it('logs out from the tree picker', async () => {
    mockApi.fetchMe.mockResolvedValue({ id: 'u1', username: 'pat' })
    mockApi.fetchTrees.mockResolvedValue([])

    await renderApp()
    await waitFor(() => expect(screen.getByRole('heading', { name: 'Jūsų šeimos medžiai' })).toBeTruthy())
    fireEvent.click(screen.getByRole('button', { name: 'Atsijungti' }))

    await waitFor(() => {
      expect(mockApi.logout).toHaveBeenCalled()
      expect(screen.getByRole('heading', { name: 'Šeimos medžio kūrimas' })).toBeTruthy()
    })
  })
})
