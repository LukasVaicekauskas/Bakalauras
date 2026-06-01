import { describe, expect, it } from 'vitest'
import type { GedcomImportStats } from './api'
import {
  defaultNewTreeNameFromGedcomFile,
  eventTypeLabel,
  formatGedcomImportNotice,
  parseDateInputUtc,
  patchDateFromInput,
  toDateInput,
  yearsOldOn,
} from './appUiUtils'

function stats(partial: Partial<GedcomImportStats> & Pick<GedcomImportStats, 'people_created'>): GedcomImportStats {
  return {
    people_created: partial.people_created,
    events_created: partial.events_created ?? 0,
    family_events_created: partial.family_events_created ?? 0,
    families_seen: partial.families_seen ?? 0,
    spouse_links: partial.spouse_links ?? 0,
    parent_links: partial.parent_links ?? 0,
    skipped_spouse: partial.skipped_spouse ?? 0,
    skipped_parent: partial.skipped_parent ?? 0,
    errors: partial.errors,
  }
}

describe('eventTypeLabel', () => {
  it('maps known GEDCOM codes', () => {
    expect(eventTypeLabel('BIRT')).toBe('Gimimas')
    expect(eventTypeLabel('DEAT')).toBe('Mirtis')
    expect(eventTypeLabel('MARR')).toBe('Santuoka')
  })

  it('returns raw code when unknown', () => {
    expect(eventTypeLabel('XYZ')).toBe('XYZ')
  })
})

describe('formatGedcomImportNotice', () => {
  it('joins core counters', () => {
    const s = formatGedcomImportNotice(
      stats({
        people_created: 2,
        events_created: 3,
        family_events_created: 1,
        families_seen: 1,
        spouse_links: 0,
        parent_links: 1,
      }),
    )
    expect(s).toContain('Importuota 2 asmenų')
    expect(s).toContain('3 gyvenimo įvykių')
    expect(s).toContain('1 tėvų ryšių')
  })

  it('mentions skipped links when non-zero', () => {
    const s = formatGedcomImportNotice(
      stats({
        people_created: 0,
        skipped_spouse: 2,
        skipped_parent: 1,
      }),
    )
    expect(s).toContain('praleista 2 sutuoktinių / 1 tėvų')
  })

  it('mentions import errors count', () => {
    const s = formatGedcomImportNotice(
      stats({
        people_created: 1,
        errors: ['a', 'b'],
      }),
    )
    expect(s).toContain('2 praneimų (žiūrėkite konsolę)')
  })
})

describe('defaultNewTreeNameFromGedcomFile', () => {
  it('strips .ged extension and appends import suffix', () => {
    expect(defaultNewTreeNameFromGedcomFile(new File([], 'Smith.ged'))).toBe('Smith · importas')
  })

  it('handles uppercase extension and long basename', () => {
    const long = 'a'.repeat(100)
    expect(defaultNewTreeNameFromGedcomFile(new File([], `${long}.GED`))).toBe(`${'a'.repeat(80)} · importas`)
  })

  it('uses default when basename empty', () => {
    expect(defaultNewTreeNameFromGedcomFile(new File([], '.ged'))).toBe('Šeimos medis · importas')
  })
})

describe('toDateInput', () => {
  it('returns empty for null or invalid', () => {
    expect(toDateInput(null)).toBe('')
    expect(toDateInput('not-a-date')).toBe('')
  })

  it('returns yyyy-mm-dd in UTC slice', () => {
    expect(toDateInput('2000-06-15T00:00:00.000Z')).toBe('2000-06-15')
  })
})

describe('parseDateInputUtc', () => {
  it('returns null for empty or bad format', () => {
    expect(parseDateInputUtc('')).toBeNull()
    expect(parseDateInputUtc('  ')).toBeNull()
    expect(parseDateInputUtc('abcd-01-01')).toBeNull()
    expect(parseDateInputUtc('2000/01/01')).toBeNull()
  })

  it('parses valid date at noon UTC', () => {
    const d = parseDateInputUtc('2001-02-03')
    expect(d).not.toBeNull()
    expect(d!.toISOString().startsWith('2001-02-03')).toBe(true)
  })
})

describe('yearsOldOn', () => {
  it('handles birthday not yet reached in calendar year', () => {
    const birth = new Date(Date.UTC(2000, 5, 15))
    const on = new Date(Date.UTC(2020, 5, 14))
    expect(yearsOldOn(birth, on)).toBe(19)
  })

  it('counts full year on or after birthday', () => {
    const birth = new Date(Date.UTC(2000, 5, 15))
    const on = new Date(Date.UTC(2020, 5, 15))
    expect(yearsOldOn(birth, on)).toBe(20)
  })
})

describe('patchDateFromInput', () => {
  it('returns empty for blank', () => {
    expect(patchDateFromInput('')).toBe('')
    expect(patchDateFromInput('   ')).toBe('')
  })

  it('returns ISO string for valid input', () => {
    const out = patchDateFromInput('1999-01-08')
    expect(out).toMatch(/^1999-01-08T12:00:00/)
  })

  it('returns empty for invalid date', () => {
    expect(patchDateFromInput('not-a-date')).toBe('')
  })
})
