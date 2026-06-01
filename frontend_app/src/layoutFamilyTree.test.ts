import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'
import { buildFamilyTreeLayout } from './layoutFamilyTree'
import type { Person, Relationship } from './types'

const testDataDir = join(dirname(fileURLToPath(import.meta.url)), 'test-data')

function loadFixture<T>(fileName: string): T {
  return JSON.parse(readFileSync(join(testDataDir, fileName), 'utf-8')) as T
}

const RelParentChild = 0
const RelMotherChild = 1
const RelFatherChild = 2
const RelSpouse = 3
const RelSibling = 4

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

describe('buildFamilyTreeLayout', () => {
  it('returns empty nodes and default canvas when no people', () => {
    const { nodes, edges, width, height } = buildFamilyTreeLayout([], [])
    expect(nodes).toHaveLength(0)
    expect(edges).toHaveLength(0)
    expect(width).toBe(600)
    expect(height).toBe(400)
  })

  it('creates one person node and no edges', () => {
    const people = [person('1', 'Ann', 'Smith')]
    const { nodes, edges } = buildFamilyTreeLayout(people, [])
    expect(nodes).toHaveLength(1)
    expect(nodes[0]!.id).toBe('1')
    expect(nodes[0]!.type).toBe('person')
    expect(edges).toHaveLength(0)
  })

  it('treats mother-child and father-child like parent edges', () => {
    const people = [person('m', 'Mom', 'X'), person('c', 'Kid', 'Y')]
    const rels: Relationship[] = [{ id: 'r1', source_person_id: 'm', target_person_id: 'c', type: RelMotherChild }]
    const { edges } = buildFamilyTreeLayout(people, rels)
    expect(edges.some((e) => e.id === 'pc:m:c')).toBe(true)
    const rels2: Relationship[] = [{ id: 'r2', source_person_id: 'm', target_person_id: 'c', type: RelFatherChild }]
    const e2 = buildFamilyTreeLayout(people, rels2).edges
    expect(e2.some((e) => e.id === 'pc:m:c')).toBe(true)
  })

  it('deduplicates duplicate parent edges for same pair', () => {
    const people = [person('p', 'P', 'A'), person('c', 'C', 'B')]
    const rels: Relationship[] = [
      { id: 'a', source_person_id: 'p', target_person_id: 'c', type: RelParentChild },
      { id: 'b', source_person_id: 'p', target_person_id: 'c', type: RelMotherChild },
    ]
    const { edges } = buildFamilyTreeLayout(people, rels)
    const pc = edges.filter((e) => e.id.startsWith('pc:'))
    expect(pc).toHaveLength(1)
  })

  it('disambiguates duplicate display names in node labels using birth year', () => {
    const people = [
      {
        ...person('1', 'Ann', 'Smith'),
        birth_date: '1990-01-01T00:00:00.000Z',
        death_date: null as string | null,
      },
      {
        ...person('2', 'Ann', 'Smith'),
        birth_date: '2001-06-01T00:00:00.000Z',
        death_date: null as string | null,
      },
    ]
    const { nodes } = buildFamilyTreeLayout(people, [])
    const labels = nodes.map((n) => (n.data as { label: string }).label)
    expect(labels.some((l) => l.includes('1990'))).toBe(true)
    expect(labels.some((l) => l.includes('2001'))).toBe(true)
  })

  it('adds dashed sibling edge when siblings share no parent in graph', () => {
    const people = [person('a', 'A', 'X'), person('b', 'B', 'Y')]
    const rels: Relationship[] = [{ id: 's', source_person_id: 'a', target_person_id: 'b', type: RelSibling }]
    const { edges } = buildFamilyTreeLayout(people, rels)
    expect(edges.some((e) => e.id.startsWith('si:'))).toBe(true)
  })

  it('creates parent-child and spouse edges', () => {
    const people = [
      person('m', 'Mary', 'X'),
      person('f', 'Fred', 'Y'),
      person('c', 'Kid', 'Z'),
    ]
    const rels: Relationship[] = [
      { id: 'r1', source_person_id: 'm', target_person_id: 'c', type: RelParentChild },
      { id: 'r2', source_person_id: 'f', target_person_id: 'c', type: RelParentChild },
      { id: 'r3', source_person_id: 'm', target_person_id: 'f', type: RelSpouse },
    ]
    const { nodes, edges } = buildFamilyTreeLayout(people, rels)
    expect(nodes).toHaveLength(3)
    const pcEdges = edges.filter((e) => e.id.startsWith('pc:'))
    const spEdges = edges.filter((e) => e.id.startsWith('sp:'))
    expect(pcEdges).toHaveLength(1)
    expect(pcEdges[0]!.type).toBe('parentChildMerged')
    expect(pcEdges[0]!.target).toBe('c')
    expect(['m', 'f']).toContain(pcEdges[0]!.source)
    expect((pcEdges[0]!.data as { coParentId?: string } | undefined)?.coParentId).toBe(
      pcEdges[0]!.source === 'm' ? 'f' : 'm',
    )
    expect(spEdges).toHaveLength(1)
    expect(spEdges[0]!.source).not.toBe(spEdges[0]!.target)
  })

  it('merges two parents into one edge per child (not four parent→child edges)', () => {
    const people = [
      person('m', 'Mary', 'X'),
      person('f', 'Fred', 'Y'),
      person('c1', 'Kid1', 'Z'),
      person('c2', 'Kid2', 'W'),
    ]
    const rels: Relationship[] = [
      { id: 'r1', source_person_id: 'm', target_person_id: 'c1', type: RelParentChild },
      { id: 'r2', source_person_id: 'f', target_person_id: 'c1', type: RelParentChild },
      { id: 'r3', source_person_id: 'm', target_person_id: 'c2', type: RelParentChild },
      { id: 'r4', source_person_id: 'f', target_person_id: 'c2', type: RelParentChild },
    ]
    const { edges } = buildFamilyTreeLayout(people, rels)
    const pc = edges.filter((e) => e.id.startsWith('pc:'))
    expect(pc).toHaveLength(2)
    expect(pc.every((e) => e.type === 'parentChildMerged')).toBe(true)
    expect(pc.every((e) => (e.data as { coParentId?: string }).coParentId)).toBe(true)
  })


  it('debug: layout from test-data/people.json + relationships.json', () => {
    const people = loadFixture<Person[]>('people.json')
    const rels = loadFixture<Relationship[]>('relationships.json')

    const result = buildFamilyTreeLayout(people, rels)

    expect(people.length).toBeGreaterThan(0)
    expect(rels.length).toBeGreaterThan(0)
    expect(result.nodes).toHaveLength
    (people.length)
  })
})
