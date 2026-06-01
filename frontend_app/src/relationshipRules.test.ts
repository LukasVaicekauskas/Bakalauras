import { describe, expect, it } from 'vitest'
import type { Relationship } from './types'
import { RelSpouse } from './types'
import {
  validateParentChildLink,
  validateSiblingLink,
  validateSpouseLink,
} from './relationshipRules'

const RelParentChild = 0

function pc(parent: string, child: string): Relationship {
  return {
    id: `pc-${parent}-${child}`,
    source_person_id: parent,
    target_person_id: child,
    type: RelParentChild,
  }
}

function spouse(a: string, b: string): Relationship {
  return {
    id: `sp-${a}-${b}`,
    source_person_id: a,
    target_person_id: b,
    type: RelSpouse,
  }
}

describe('validateParentChildLink', () => {
  it('rejects self-link', () => {
    expect(validateParentChildLink('x', 'x', [])).toContain('savimi')
  })

  it('rejects spouse as parent', () => {
    const rels = [spouse('p', 'c')]
    expect(validateParentChildLink('p', 'c', rels)).toContain('Sutuoktinis')
  })

  it('allows simple parent when no conflict', () => {
    expect(validateParentChildLink('p', 'c', [])).toBeNull()
  })

  it('rejects sibling as parent/child', () => {
    const rels = [pc('dad', 'a'), pc('dad', 'b')]
    expect(validateParentChildLink('a', 'b', rels)).toContain('Brolis')
  })

  it('rejects making a descendant a parent (cycle)', () => {
    const rels = [pc('p', 'c'), pc('c', 'gc')]
    expect(validateParentChildLink('gc', 'p', rels)).toContain('palikuon')
  })

  it('rejects two parents who are siblings', () => {
    const rels = [pc('m1', 'kid'), pc('dad', 'm1'), pc('dad', 'm2'), pc('m2', 'kid')]
    expect(validateParentChildLink('m2', 'kid', rels)).toContain('Vaiko tėvai')
  })

  it('rejects link when child is spouse of an ancestor of the proposed parent (implementation rule)', () => {
    const rels = [pc('gp', 'p'), pc('p', 'c'), spouse('gp', 'step')]
    expect(validateParentChildLink('c', 'step', rels)).toContain('protėvio sutuoktiniu')
  })
})

describe('validateSiblingLink', () => {
  it('rejects when already spouses', () => {
    const rels = [spouse('a', 'b')]
    expect(validateSiblingLink('a', 'b', rels)).toContain('susituokę')
  })

  it('rejects ancestor as sibling', () => {
    const rels = [pc('p', 'c')]
    expect(validateSiblingLink('p', 'c', rels)).toContain('protėvio')
  })

  it('rejects cousins as siblings', () => {
    const rels = [
      pc('gp', 'p1'),
      pc('gp', 'p2'),
      pc('p1', 'c1'),
      pc('p2', 'c2'),
    ]
    expect(validateSiblingLink('c1', 'c2', rels)).toContain('Pusbroliai')
  })

  it('allows full siblings via shared parent', () => {
    const rels = [pc('p', 'a'), pc('p', 'b')]
    expect(validateSiblingLink('a', 'b', rels)).toBeNull()
  })

  it('rejects aunt/uncle vs niece/nephew', () => {
    const rels = [pc('gp', 'p'), pc('gp', 'aunt'), pc('p', 'kid')]
    expect(validateSiblingLink('aunt', 'kid', rels)).toContain('tetos')
  })
})

describe('validateSpouseLink', () => {
  it('allows unrelated pair', () => {
    expect(validateSpouseLink('a', 'b', [])).toBeNull()
  })

  it('rejects cousin marriage within depth', () => {
    const rels = [
      pc('gp', 'p1'),
      pc('gp', 'p2'),
      pc('p1', 'c1'),
      pc('p2', 'c2'),
    ]
    expect(validateSpouseLink('c1', 'c2', rels)).toContain('Pusbroliai')
  })
})
