import type { GedcomImportStats } from './api'

export const EVENT_TYPE_OPTIONS: { value: string; label: string }[] = [
  { value: 'BIRT', label: 'Gimimas' },
  { value: 'CHR', label: 'Krikštas' },
  { value: 'DEAT', label: 'Mirtis' },
  { value: 'BURI', label: 'Laidojimas' },
  { value: 'MARR', label: 'Santuoka' },
  { value: 'DIV', label: 'Skyrybos' },
  { value: 'RESI', label: 'Gyvenamoji vieta' },
  { value: 'OCCU', label: 'Profesija' },
  { value: 'IMMI', label: 'Imigracija' },
  { value: 'EMIG', label: 'Emigracija' },
  { value: 'CENS', label: 'Surašymas' },
  { value: 'NATU', label: 'Naturalizacija' },
  { value: 'GRAD', label: 'Mokslų Baigimas' },
  { value: 'EVEN', label: 'Kita' },
]

export function eventTypeLabel(t: string): string {
  return EVENT_TYPE_OPTIONS.find((o) => o.value === t)?.label ?? t
}

export function formatGedcomImportNotice(st: GedcomImportStats): string {
  const parts = [
    `Importuota ${st.people_created} asmenų`,
    `${st.events_created} gyvenimo įvykių`,
    `${st.family_events_created} šeimos įvykių`,
    `${st.families_seen} šeimų`,
    `${st.spouse_links} sutuoktinių ryšių`,
    `${st.parent_links} tėvų ryšių`,
  ]
  if (st.skipped_spouse || st.skipped_parent) {
    parts.push(`praleista ${st.skipped_spouse} sutuoktinių / ${st.skipped_parent} tėvų`)
  }
  if (st.errors?.length) {
    parts.push(`${st.errors.length} praneimų (žiūrėkite konsolę)`)
  }
  return parts.join(' · ')
}

export function defaultNewTreeNameFromGedcomFile(file: File): string {
  const base = file.name.replace(/\.(ged|GED|txt)$/i, '').trim() || 'Šeimos medis'
  const short = base.slice(0, 80)
  return `${short} · importas`
}

export function toDateInput(iso: string | null): string {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  return d.toISOString().slice(0, 10)
}

export function parseDateInputUtc(yyyyMmDd: string): Date | null {
  const t = yyyyMmDd.trim()
  if (!t) return null
  if (!/^\d{4}-\d{2}-\d{2}$/.test(t)) return null
  const d = new Date(t + 'T12:00:00.000Z')
  if (Number.isNaN(d.getTime())) return null
  return d
}

export function yearsOldOn(birth: Date, on: Date): number {
  let years = on.getUTCFullYear() - birth.getUTCFullYear()
  const monthDelta = on.getUTCMonth() - birth.getUTCMonth()
  if (monthDelta < 0 || (monthDelta === 0 && on.getUTCDate() < birth.getUTCDate())) {
    years -= 1
  }
  return years
}

export function patchDateFromInput(yyyyMmDd: string): string {
  const t = yyyyMmDd.trim()
  if (!t) return ''
  const d = new Date(t + 'T12:00:00.000Z')
  if (Number.isNaN(d.getTime())) return ''
  return d.toISOString()
}
