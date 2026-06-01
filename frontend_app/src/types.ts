export interface Person {
  id: string
  given_name: string
  family_name: string
  gender: number
  birth_date: string | null
  death_date: string | null
  notes: string
  photo_path: string
}

export function displayName(p: Person): string {
  const full = `${p.given_name} ${p.family_name}`.trim()
  return full || p.id
}

export interface Relationship {
  id: string
  source_person_id: string
  target_person_id: string
  type: number
}

const RelParentChild = 0
const RelMotherChild = 1
const RelFatherChild = 2
export const RelSpouse = 3
export const RelSibling = 4

export function isParentType(t: number): boolean {
  return t === RelParentChild || t === RelMotherChild || t === RelFatherChild
}
