import { describe, expect, it } from 'vitest'
import { displayName, isParentType, RelSpouse, RelSibling } from './types'
import type { Person } from './types'

function person(partial: Partial<Person> & Pick<Person, 'id'>): Person {
  return {
    given_name: '',
    family_name: '',
    gender: 0,
    birth_date: null,
    death_date: null,
    notes: '',
    photo_path: '',
    ...partial,
  }
}

describe('displayName', () => {
  it('joins given and family name', () => {
    expect(displayName(person({ id: '1', given_name: 'A', family_name: 'B' }))).toBe('A B')
  })

  it('falls back to id when names empty', () => {
    expect(displayName(person({ id: 'uuid-1' }))).toBe('uuid-1')
  })

  it('trims to empty full name uses id', () => {
    expect(displayName(person({ id: 'id-only', given_name: '   ', family_name: '' }))).toBe('id-only')
  })
})

describe('isParentType', () => {
  it('is true for parent, mother, father link types', () => {
    expect(isParentType(0)).toBe(true)
    expect(isParentType(1)).toBe(true)
    expect(isParentType(2)).toBe(true)
  })

  it('is false for spouse and sibling', () => {
    expect(isParentType(RelSpouse)).toBe(false)
    expect(isParentType(RelSibling)).toBe(false)
  })

  it('is false for arbitrary non-parent codes', () => {
    expect(isParentType(99)).toBe(false)
    expect(isParentType(-1)).toBe(false)
  })
})
