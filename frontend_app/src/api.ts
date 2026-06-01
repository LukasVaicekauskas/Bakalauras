import type { Person, Relationship } from './types'

const jsonHeaders = { 'Content-Type': 'application/json' }

const cred: RequestInit = { credentials: 'include' }

function treeBase(treeId: string): string {
  return `/api/trees/${encodeURIComponent(treeId)}`
}

type CreatePersonPayload = {
  id?: string
  given_name?: string
  family_name?: string
  gender?: number
  birth_date?: string | null
  death_date?: string | null
  notes?: string
  photo_path?: string
}

type PatchPersonPayload = {
  given_name?: string
  family_name?: string
  gender?: number
  birth_date?: string
  death_date?: string
  notes?: string
  photo_path?: string
}

async function throwIfBadStatus(r: Response): Promise<void> {
  if (r.ok) return
  const body = (await r.text()).trim()
  throw new Error(body || `${r.status} ${r.statusText}`.trim())
}

export type User = { id: string; username: string }

export async function fetchMe(): Promise<User | null> {
  const r = await fetch('/api/auth/me', { ...cred })
  if (r.status === 401) return null
  await throwIfBadStatus(r)
  return r.json() as Promise<User>
}

export async function register(login: string, password: string, passwordRepeat: string): Promise<User> {
  const r = await fetch('/api/auth/register', {
    method: 'POST',
    headers: jsonHeaders,
    body: JSON.stringify({ login, password, password_repeat: passwordRepeat }),
    ...cred,
  })
  await throwIfBadStatus(r)
  return r.json() as Promise<User>
}

export async function login(login: string, password: string): Promise<User> {
  const r = await fetch('/api/auth/login', {
    method: 'POST',
    headers: jsonHeaders,
    body: JSON.stringify({ login, password }),
    ...cred,
  })
  await throwIfBadStatus(r)
  return r.json() as Promise<User>
}

export async function logout(): Promise<void> {
  const r = await fetch('/api/auth/logout', { method: 'POST', ...cred })
  await throwIfBadStatus(r)
}

export type FamilyTree = { id: string; name: string; created_at: string }

export async function fetchTrees(): Promise<FamilyTree[]> {
  const r = await fetch('/api/trees', { ...cred })
  await throwIfBadStatus(r)
  return r.json() as Promise<FamilyTree[]>
}

export async function createTree(name: string): Promise<FamilyTree> {
  const r = await fetch('/api/trees', {
    method: 'POST',
    headers: jsonHeaders,
    body: JSON.stringify({ name }),
    ...cred,
  })
  await throwIfBadStatus(r)
  return r.json() as Promise<FamilyTree>
}

export async function patchTree(treeId: string, name: string): Promise<FamilyTree> {
  const r = await fetch(`${treeBase(treeId)}/`, {
    method: 'PATCH',
    headers: jsonHeaders,
    body: JSON.stringify({ name }),
    ...cred,
  })
  await throwIfBadStatus(r)
  return r.json() as Promise<FamilyTree>
}

export async function deleteTree(treeId: string): Promise<void> {
  const r = await fetch(`${treeBase(treeId)}/`, { method: 'DELETE', ...cred })
  await throwIfBadStatus(r)
}

export async function fetchPeople(treeId: string): Promise<Person[]> {
  const r = await fetch(`${treeBase(treeId)}/people`, { ...cred })
  await throwIfBadStatus(r)
  return r.json() as Promise<Person[]>
}

export async function fetchPerson(treeId: string, id: string): Promise<Person> {
  const r = await fetch(`${treeBase(treeId)}/people/${encodeURIComponent(id)}`, { ...cred })
  await throwIfBadStatus(r)
  return r.json() as Promise<Person>
}

export async function fetchRelationships(treeId: string): Promise<Relationship[]> {
  const r = await fetch(`${treeBase(treeId)}/relationships`, { ...cred })
  await throwIfBadStatus(r)
  return r.json() as Promise<Relationship[]>
}

export async function createPerson(treeId: string, p: CreatePersonPayload): Promise<Person> {
  const r = await fetch(`${treeBase(treeId)}/people`, {
    method: 'POST',
    headers: jsonHeaders,
    body: JSON.stringify(p),
    ...cred,
  })
  await throwIfBadStatus(r)
  return r.json() as Promise<Person>
}

export async function patchPerson(treeId: string, id: string, patch: PatchPersonPayload): Promise<Person> {
  const r = await fetch(`${treeBase(treeId)}/people/${encodeURIComponent(id)}`, {
    method: 'PATCH',
    headers: jsonHeaders,
    body: JSON.stringify(patch),
    ...cred,
  })
  await throwIfBadStatus(r)
  return r.json() as Promise<Person>
}

export async function deletePerson(treeId: string, id: string): Promise<void> {
  const r = await fetch(`${treeBase(treeId)}/people/${encodeURIComponent(id)}`, { method: 'DELETE', ...cred })
  await throwIfBadStatus(r)
}

export interface PersonContext {
  parents: Person[]
  children: Person[]
  spouses: Person[]
  siblings: Person[]
  mother?: Person
  father?: Person
}

export async function fetchPersonContext(treeId: string, id: string): Promise<PersonContext> {
  const r = await fetch(`${treeBase(treeId)}/people/${encodeURIComponent(id)}/context`, { ...cred })
  await throwIfBadStatus(r)
  return r.json() as Promise<PersonContext>
}

type TwoPersonLinkBody = { person_id: string; other_id: string }
type ParentChildLinkBody = { parent_id: string; child_id: string }

async function postJSON(
  treeId: string,
  path: string,
  body: TwoPersonLinkBody | ParentChildLinkBody,
): Promise<void> {
  const r = await fetch(`${treeBase(treeId)}${path}`, {
    method: 'POST',
    headers: jsonHeaders,
    body: JSON.stringify(body),
    ...cred,
  })
  await throwIfBadStatus(r)
}

async function deleteJSON(
  treeId: string,
  path: string,
  body: TwoPersonLinkBody | ParentChildLinkBody,
): Promise<void> {
  const r = await fetch(`${treeBase(treeId)}${path}`, {
    method: 'DELETE',
    headers: jsonHeaders,
    body: JSON.stringify(body),
    ...cred,
  })
  await throwIfBadStatus(r)
}

export const links = {
  spouse: (treeId: string, person_id: string, other_id: string) =>
    postJSON(treeId, '/links/spouse', { person_id, other_id }),
  sibling: (treeId: string, person_id: string, other_id: string) =>
    postJSON(treeId, '/links/sibling', { person_id, other_id }),
  motherChild: (treeId: string, parent_id: string, child_id: string) =>
    postJSON(treeId, '/links/mother-child', { parent_id, child_id }),
  fatherChild: (treeId: string, parent_id: string, child_id: string) =>
    postJSON(treeId, '/links/father-child', { parent_id, child_id }),
  unlinkSpouse: (treeId: string, person_id: string, other_id: string) =>
    deleteJSON(treeId, '/links/spouse', { person_id, other_id }),
  unlinkSibling: (treeId: string, person_id: string, other_id: string) =>
    deleteJSON(treeId, '/links/sibling', { person_id, other_id }),
  unlinkParentChild: (treeId: string, parent_id: string, child_id: string) =>
    deleteJSON(treeId, '/links/parent-child', { parent_id, child_id }),
  unlinkMother: (treeId: string, parent_id: string, child_id: string) =>
    deleteJSON(treeId, '/links/mother-child', { parent_id, child_id }),
  unlinkFather: (treeId: string, parent_id: string, child_id: string) =>
    deleteJSON(treeId, '/links/father-child', { parent_id, child_id }),
}

export async function unlinkAnyParentChild(treeId: string, parentId: string, childId: string): Promise<void> {
  await links.unlinkParentChild(treeId, parentId, childId)
  await links.unlinkMother(treeId, parentId, childId)
  await links.unlinkFather(treeId, parentId, childId)
}

export interface GedcomImportStats {
  people_created: number
  events_created: number
  family_events_created: number
  families_seen: number
  spouse_links: number
  parent_links: number
  skipped_spouse: number
  skipped_parent: number
  errors?: string[]
}

export async function exportGedcom(treeId: string): Promise<void> {
  const r = await fetch(`${treeBase(treeId)}/gedcom/export`, { ...cred })
  await throwIfBadStatus(r)
  const blob = await r.blob()
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = 'familytree.ged'
  a.click()
  URL.revokeObjectURL(url)
}

export async function importGedcom(treeId: string, file: File): Promise<GedcomImportStats> {
  const text = await file.text()
  const r = await fetch(`${treeBase(treeId)}/gedcom/import`, {
    method: 'POST',
    headers: { 'Content-Type': 'text/plain; charset=utf-8' },
    body: text,
    ...cred,
  })
  await throwIfBadStatus(r)
  return r.json() as Promise<GedcomImportStats>
}

export interface Attachment {
  id: string
  person_id: string
  original_name: string
  mime_type: string
  description: string
  created_at: string
  url: string
}

export async function listAttachments(treeId: string, personId: string): Promise<Attachment[]> {
  const r = await fetch(`${treeBase(treeId)}/people/${encodeURIComponent(personId)}/attachments`, { ...cred })
  await throwIfBadStatus(r)
  return r.json() as Promise<Attachment[]>
}

export async function uploadAttachment(
  treeId: string,
  personId: string,
  file: File,
  description?: string,
): Promise<Attachment> {
  const fd = new FormData()
  fd.append('file', file)
  if (description?.trim()) fd.append('description', description.trim())
  const r = await fetch(`${treeBase(treeId)}/people/${encodeURIComponent(personId)}/attachments`, {
    method: 'POST',
    body: fd,
    ...cred,
  })
  await throwIfBadStatus(r)
  return r.json() as Promise<Attachment>
}

export async function deleteAttachment(treeId: string, attachmentId: string): Promise<void> {
  const r = await fetch(`${treeBase(treeId)}/attachments/${encodeURIComponent(attachmentId)}`, {
    method: 'DELETE',
    ...cred,
  })
  await throwIfBadStatus(r)
}

export interface PersonEvent {
  id: string
  person_id: string
  event_type: string
  date_text: string
  place: string
  notes: string
  created_at: string
}

type CreatePersonEventPayload = {
  event_type: string
  date_text?: string
  place?: string
  notes?: string
}

type PatchPersonEventPayload = Partial<{
  event_type: string
  date_text: string
  place: string
  notes: string
}>

export async function listPersonEvents(treeId: string, personId: string): Promise<PersonEvent[]> {
  const r = await fetch(`${treeBase(treeId)}/people/${encodeURIComponent(personId)}/events`, { ...cred })
  await throwIfBadStatus(r)
  return r.json() as Promise<PersonEvent[]>
}

export async function createPersonEvent(
  treeId: string,
  personId: string,
  body: CreatePersonEventPayload,
): Promise<PersonEvent> {
  const r = await fetch(`${treeBase(treeId)}/people/${encodeURIComponent(personId)}/events`, {
    method: 'POST',
    headers: jsonHeaders,
    body: JSON.stringify(body),
    ...cred,
  })
  await throwIfBadStatus(r)
  return r.json() as Promise<PersonEvent>
}

export async function patchEvent(treeId: string, eventId: string, body: PatchPersonEventPayload): Promise<PersonEvent> {
  const r = await fetch(`${treeBase(treeId)}/events/${encodeURIComponent(eventId)}`, {
    method: 'PATCH',
    headers: jsonHeaders,
    body: JSON.stringify(body),
    ...cred,
  })
  await throwIfBadStatus(r)
  return r.json() as Promise<PersonEvent>
}

export async function deleteEvent(treeId: string, eventId: string): Promise<void> {
  const r = await fetch(`${treeBase(treeId)}/events/${encodeURIComponent(eventId)}`, { method: 'DELETE', ...cred })
  await throwIfBadStatus(r)
}
