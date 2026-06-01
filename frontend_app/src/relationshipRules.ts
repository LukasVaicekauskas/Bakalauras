import type { Relationship } from './types'
import { isParentType, RelSibling } from './types'

const RelSpouse = 3

function hasSymmetricLink(rels: Relationship[], typ: number, aId: string, bId: string): boolean {
  return rels.some(
    (r) =>
      r.type === typ &&
      ((r.source_person_id === aId && r.target_person_id === bId) ||
        (r.source_person_id === bId && r.target_person_id === aId)),
  )
}

function getParentIds(personId: string, rels: Relationship[]): Set<string> {
  const out = new Set<string>()
  for (const r of rels) {
    if (!isParentType(r.type)) continue
    if (r.target_person_id !== personId) continue
    if (r.source_person_id) out.add(r.source_person_id)
  }
  return out
}

function shareAParent(aId: string, bId: string, rels: Relationship[]): boolean {
  const aParents = getParentIds(aId, rels)
  if (aParents.size === 0) return false
  const bParents = getParentIds(bId, rels)
  if (bParents.size === 0) return false
  for (const p of aParents) if (bParents.has(p)) return true
  return false
}

function isSiblingLike(aId: string, bId: string, rels: Relationship[]): boolean {
  return hasSymmetricLink(rels, RelSibling, aId, bId) || shareAParent(aId, bId, rels)
}

function getAncestorsTransitive(personId: string, rels: Relationship[], maxDepth: number): Set<string> {
  const parentsByChild = new Map<string, string[]>()
  for (const r of rels) {
    if (!isParentType(r.type)) continue
    const cur = parentsByChild.get(r.target_person_id) ?? []
    cur.push(r.source_person_id)
    parentsByChild.set(r.target_person_id, cur)
  }

  const seen = new Set<string>()
  let q: string[] = [personId]
  let depth = 0
  while (q.length > 0 && depth < maxDepth) {
    const next: string[] = []
    for (const curId of q) {
      const parents = parentsByChild.get(curId) ?? []
      for (const p of parents) {
        if (!p || seen.has(p)) continue
        seen.add(p)
        next.push(p)
      }
    }
    q = next
    depth++
  }
  return seen
}

function isAncestorOf(ancestorId: string, descendantId: string, rels: Relationship[]): boolean {
  return getAncestorsTransitive(descendantId, rels, 20).has(ancestorId)
}

function isSpouseOfAnyAncestor(descendantId: string, personId: string, rels: Relationship[]): boolean {
  const anc = getAncestorsTransitive(descendantId, rels, 20)
  if (anc.size === 0) return false
  for (const aId of anc) {
    if (hasSymmetricLink(rels, RelSpouse, aId, personId)) return true
  }
  return false
}

function haveCommonAncestorWithinDepth(aId: string, bId: string, rels: Relationship[], maxDepth: number): boolean {
  if (maxDepth <= 0) return false
  const aAnc = getAncestorsTransitive(aId, rels, maxDepth)
  if (aAnc.size === 0) return false
  const bAnc = getAncestorsTransitive(bId, rels, maxDepth)
  if (bAnc.size === 0) return false
  for (const id of aAnc) if (bAnc.has(id)) return true
  return false
}

function isAuntUncleNieceNephew(aId: string, bId: string, rels: Relationship[]): boolean {
  for (const parentId of getParentIds(bId, rels)) {
    if (isSiblingLike(aId, parentId, rels)) return true
  }
  for (const parentId of getParentIds(aId, rels)) {
    if (isSiblingLike(bId, parentId, rels)) return true
  }
  return false
}

export function validateSpouseLink(aId: string, bId: string, rels: Relationship[]): string | null {
  if (isAuntUncleNieceNephew(aId, bId, rels)) return 'Teta/dėdė negali būti santuokoje su sūnėnu/dukterėčia.'
  if (haveCommonAncestorWithinDepth(aId, bId, rels, 4)) return 'Pusbroliai/pusseserys negali būti sutuoktiniais.'
  return null
}

export function validateSiblingLink(aId: string, bId: string, rels: Relationship[]): string | null {
  if (hasSymmetricLink(rels, RelSpouse, aId, bId)) return 'Broliai/seserys negali būti susituokę.'
  if (isAncestorOf(aId, bId, rels) || isAncestorOf(bId, aId, rels)) {
    return 'Negalima nustatyti protėvio ar palikuonio kaip brolio/sesers.'
  }
  if (isAuntUncleNieceNephew(aId, bId, rels)) {
    return 'Negalima nustatyti tetos/dėdės ir sūnėno/dukterėčios kaip brolio/sesers.'
  }
  if (haveCommonAncestorWithinDepth(aId, bId, rels, 4) && !shareAParent(aId, bId, rels)) {
    return 'Pusbroliai/pusseserys negali būti broliais/seserimis.'
  }
  return null
}

export function validateParentChildLink(parentId: string, childId: string, rels: Relationship[]): string | null {
  if (!parentId || !childId) return null
  if (parentId === childId) return 'Negalima susieti asmens su savimi.'
  if (hasSymmetricLink(rels, RelSpouse, parentId, childId)) return 'Sutuoktinis negali būti nustatytas kaip tėvas/vaikas.'
  if (isSiblingLike(parentId, childId, rels)) return 'Brolis/sesuo negali būti nustatytas kaip tėvas/vaikas.'

  for (const existingParentId of getParentIds(childId, rels)) {
    if (!existingParentId || existingParentId === parentId) continue
    if (isSiblingLike(parentId, existingParentId, rels)) return 'Vaiko tėvai negali būti broliai/seserys.'
  }

  if (isAncestorOf(childId, parentId, rels)) return 'Negalima nustatyti palikuonio kaip tėvo (sukurtų ciklą).'
  if (isAncestorOf(parentId, childId, rels)) return 'Negalima nustatyti protėvio kaip tiesioginio tėvo.'

  if (isSpouseOfAnyAncestor(parentId, childId, rels)) {
    return 'Negalima nustatyti tėvo/vaiko ryšio su protėvio sutuoktiniu.'
  }
  return null
}
