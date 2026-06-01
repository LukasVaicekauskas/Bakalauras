import { MarkerType, type Edge, type Node } from '@xyflow/react'
import type { Person, Relationship } from './types'
import { RelSibling, RelSpouse, displayName, isParentType } from './types'

const NODE_W = 140
const NODE_H = 128
const GAP_X = 80
const GAP_X_FAMILY = 140
const SPOUSE_GAP_X = 20
const SIBLING_GAP_X = 40
const GAP_Y = 56
const PAD_X = 56
const PAD_Y = 40

class DSU {
  private p = new Map<string, string>()
  find(x: string): string {
    let r = this.p.get(x)
    if (r === undefined) {
      this.p.set(x, x)
      return x
    }
    if (r !== x) {
      r = this.find(r)
      this.p.set(x, r)
    }
    return r
  }
  union(a: string, b: string): void {
    const ra = this.find(a)
    const rb = this.find(b)
    if (ra !== rb) this.p.set(ra, rb)
  }
}

function spousePairKey(a: string, b: string): string {
  return a < b ? `${a}|${b}` : `${b}|${a}`
}

function spouseLeftFirst(a: string, b: string, personById: Map<string, Person>): [string, string] {
  const na = displayName(personById.get(a)!)
  const nb = displayName(personById.get(b)!)
  return na.localeCompare(nb) <= 0 ? [a, b] : [b, a]
}

function* permutationsOf<T>(arr: T[]): Generator<T[]> {
  if (arr.length <= 1) {
    yield [...arr]
    return
  }
  for (let i = 0; i < arr.length; i++) {
    const head = arr[i]!
    const rest = arr.filter((_, j) => j !== i)
    for (const p of permutationsOf(rest)) {
      yield [head, ...p]
    }
  }
}

function orderRowCluster(
  ids: string[],
  spousePairsAll: [string, string][],
  siblingPairsAll: [string, string][],
  personById: Map<string, Person>,
): string[] {
  const idSet = new Set(ids)
  if (ids.length <= 1) return [...ids]

  const spousesIn = spousePairsAll.filter(([a, b]) => idSet.has(a) && idSet.has(b))
  const siblingsIn = siblingPairsAll.filter(([a, b]) => idSet.has(a) && idSet.has(b))

  if (ids.length > 8) {
    return [...ids].sort((a, b) =>
      displayName(personById.get(a)!).localeCompare(displayName(personById.get(b)!)),
    )
  }

  let best: string[] | undefined
  let bestScore = Number.POSITIVE_INFINITY

  for (const perm of permutationsOf(ids)) {
    const idx = new Map(perm.map((id, i) => [id, i]))
    let bad = false
    for (const [a, b] of spousesIn) {
      const ia = idx.get(a)!
      const ib = idx.get(b)!
      if (Math.abs(ia - ib) !== 1) {
        bad = true
        break
      }
      const [left, right] = spouseLeftFirst(a, b, personById)
      if (idx.get(left)! >= idx.get(right)!) {
        bad = true
        break
      }
    }
    if (bad) continue

    let score = 0
    for (const [a, b] of siblingsIn) {
      score += Math.abs(idx.get(a)! - idx.get(b)!)
    }
    const tieKey = perm.map((id) => displayName(personById.get(id)!)).join('|')
    const bestKey = best?.map((id) => displayName(personById.get(id)!)).join('|') ?? ''
    if (score < bestScore || (score === bestScore && tieKey.localeCompare(bestKey) < 0)) {
      bestScore = score
      best = perm
    }
  }

  if (best) return best
  return [...ids].sort((a, b) =>
    displayName(personById.get(a)!).localeCompare(displayName(personById.get(b)!)),
  )
}

export function buildFamilyTreeLayout(
  people: Person[],
  rels: Relationship[],
): { nodes: Node[]; edges: Edge[]; width: number; height: number } {
  if (people.length === 0) {
    return { nodes: [], edges: [], width: 600, height: 400 }
  }

  const nameCounts = new Map<string, number>()
  for (const p of people) {
    const n = displayName(p)
    nameCounts.set(n, (nameCounts.get(n) ?? 0) + 1)
  }

  function yearFromDateText(s: string | null | undefined): string {
    const t = (s ?? '').trim()
    const m = t.match(/^(\d{4})/)
    return m?.[1] ?? ''
  }

  function labelForPerson(p: Person): string {
    const base = displayName(p)
    if ((nameCounts.get(base) ?? 0) <= 1) return base
    const by = yearFromDateText(p.birth_date)
    const dy = yearFromDateText(p.death_date)
    const years = by || dy ? `${by || '?'}–${dy || ''}`.replace(/–$/, '') : ''
    return years ? `${base} (${years})` : base
  }

  const parentEdges: { parentId: string; childId: string }[] = []
  const seenPE = new Set<string>()
  for (const r of rels) {
    if (!isParentType(r.type)) continue
    const key = `${r.source_person_id}->${r.target_person_id}`
    if (seenPE.has(key)) continue
    seenPE.add(key)
    parentEdges.push({ parentId: r.source_person_id, childId: r.target_person_id })
  }

  const spousePairs: [string, string][] = []
  const seenSp = new Set<string>()
  for (const r of rels) {
    if (r.type !== RelSpouse || r.source_person_id === r.target_person_id) continue
    const a = r.source_person_id
    const b = r.target_person_id
    const lo = a < b ? a : b
    const hi = a < b ? b : a
    const k = `${lo}|${hi}`
    if (seenSp.has(k)) continue
    seenSp.add(k)
    spousePairs.push([lo, hi])
  }

  const siblingPairs: [string, string][] = []
  const seenSi = new Set<string>()
  for (const r of rels) {
    if (r.type !== RelSibling || r.source_person_id === r.target_person_id) continue
    const a = r.source_person_id
    const b = r.target_person_id
    const lo = a < b ? a : b
    const hi = a < b ? b : a
    const k = `${lo}|${hi}`
    if (seenSi.has(k)) continue
    seenSi.add(k)
    siblingPairs.push([lo, hi])
  }

  const personById = new Map(people.map((p) => [p.id, p]))

  const childrenByParent = new Map<string, string[]>()
  for (const e of parentEdges) {
    const list = childrenByParent.get(e.parentId) ?? []
    if (!list.includes(e.childId)) list.push(e.childId)
    childrenByParent.set(e.parentId, list)
  }

  const indegree = new Map<string, number>()
  for (const p of people) indegree.set(p.id, 0)
  for (const { childId } of parentEdges) {
    indegree.set(childId, (indegree.get(childId) ?? 0) + 1)
  }

  const gen = new Map<string, number>()
  let q: string[] = [...indegree.entries()].filter(([, v]) => v === 0).map(([k]) => k)
  if (q.length === 0) q = people.map((p) => p.id)

  const queue = [...q]
  while (queue.length > 0) {
    const id = queue.shift()!
    const baseGen = gen.get(id) ?? 0
    const children = childrenByParent.get(id)
    if (!children) continue
    for (const childId of children) {
      const nextGen = baseGen + 1
      const ex = gen.get(childId)
      if (ex === undefined || nextGen > ex) gen.set(childId, nextGen)
      indegree.set(childId, (indegree.get(childId) ?? 0) - 1)
      if ((indegree.get(childId) ?? 0) <= 0) queue.push(childId)
    }
  }

  for (const p of people) {
    if (!gen.has(p.id)) gen.set(p.id, 0)
  }

  const genAlign = new DSU()
  for (const p of people) genAlign.find(p.id)
  for (const [a, b] of spousePairs) {
    genAlign.union(a, b)
  }
  for (const [a, b] of siblingPairs) {
    genAlign.union(a, b)
  }

  let stable = false
  for (let iter = 0; iter < 4 * people.length && !stable; iter++) {
    stable = true
    for (const { parentId, childId } of parentEdges) {
      const pg = gen.get(parentId) ?? 0
      const need = pg + 1
      const cg = gen.get(childId) ?? 0
      if (cg < need) {
        gen.set(childId, need)
        stable = false
      }
    }
    const compPeak = new Map<string, number>()
    for (const p of people) {
      const r = genAlign.find(p.id)
      const g = gen.get(p.id) ?? 0
      compPeak.set(r, Math.max(compPeak.get(r) ?? 0, g))
    }
    for (const p of people) {
      const peak = compPeak.get(genAlign.find(p.id)) ?? 0
      if ((gen.get(p.id) ?? 0) !== peak) {
        gen.set(p.id, peak)
        stable = false
      }
    }
  }

  const maxGen = Math.max(0, ...gen.values())
  const rows: Person[][] = []
  for (let g = 0; g <= maxGen; g++) {
    rows.push(people.filter((p) => gen.get(p.id) === g))
  }

  const nodesMap = new Map<string, { x: number; y: number }>()
  let maxX = 0
  let maxY = 0

  const placedCenterX = new Map<string, number>()
  const spousePairKeySet = new Set(spousePairs.map(([a, b]) => spousePairKey(a, b)))

  const parentsByChild = new Map<string, string[]>()
  for (const e of parentEdges) {
    const list = parentsByChild.get(e.childId) ?? []
    if (!list.includes(e.parentId)) list.push(e.parentId)
    parentsByChild.set(e.childId, list)
  }

  for (let row = 0; row < rows.length; row++) {
    const rowPeople = rows[row]!
    const rowIds = new Set(rowPeople.map((p) => p.id))

    function desiredCenterXForPerson(personId: string): number {
      const ps = parentsByChild.get(personId)
      if (!ps || ps.length === 0) return Number.POSITIVE_INFINITY
      const centers: number[] = []
      for (const pid of ps) {
        const c = placedCenterX.get(pid)
        if (c !== undefined) centers.push(c)
      }
      if (centers.length === 0) return Number.POSITIVE_INFINITY
      return centers.reduce((a, b) => a + b, 0) / centers.length
    }

    const dsu = new DSU()
    for (const p of rowPeople) dsu.find(p.id)

    const sibGroups = new Map<string, string[]>()
    for (const p of rowPeople) {
      const ps = parentsByChild.get(p.id)
      if (!ps || ps.length === 0) continue
      const par = [...ps].sort()
      let key = ''
      if (par.length === 1) {
        key = `P:${par[0]!}`
      } else {
        key = `C:${spousePairKey(par[0]!, par[1]!)}`
      }
      const list = sibGroups.get(key) ?? []
      list.push(p.id)
      sibGroups.set(key, list)
    }
    for (const ids of sibGroups.values()) {
      if (ids.length < 2) continue
      const head = ids[0]!
      for (let i = 1; i < ids.length; i++) dsu.union(head, ids[i]!)
    }
    for (const [a, b] of siblingPairs) {
      if (rowIds.has(a) && rowIds.has(b)) dsu.union(a, b)
    }
    for (const [a, b] of spousePairs) {
      if (rowIds.has(a) && rowIds.has(b)) dsu.union(a, b)
    }

    const clusterRoots = new Map<string, string[]>()
    for (const p of rowPeople) {
      const r = dsu.find(p.id)
      const list = clusterRoots.get(r) ?? []
      list.push(p.id)
      clusterRoots.set(r, list)
    }

    const items: { members: string[]; desired: number; sortKey: string }[] = []

    for (const ids of clusterRoots.values()) {
      const sortedIds = [...ids].sort((a, b) =>
        displayName(personById.get(a)!).localeCompare(displayName(personById.get(b)!)),
      )
      const members = orderRowCluster(sortedIds, spousePairs, siblingPairs, personById)
      const desires = members.map(desiredCenterXForPerson).filter((x) => Number.isFinite(x))
      const desired =
        desires.length > 0 ? desires.reduce((a, b) => a + b, 0) / desires.length : Number.POSITIVE_INFINITY
      const sortKey = members.map((id) => displayName(personById.get(id)!)).join('|')
      items.push({ members, desired, sortKey })
    }

    items.sort((a, b) => {
      const da = Number.isFinite(a.desired) ? a.desired : Number.POSITIVE_INFINITY
      const db = Number.isFinite(b.desired) ? b.desired : Number.POSITIVE_INFINITY
      if (da !== db) return da - db
      return a.sortKey.localeCompare(b.sortKey)
    })

    function gapBetweenPeople(a: string, b: string): number {
      return spousePairKeySet.has(spousePairKey(a, b)) ? SPOUSE_GAP_X : SIBLING_GAP_X
    }

    function measureItemWidth(m: string[]): number {
      let w = NODE_W
      for (let i = 0; i < m.length - 1; i++) {
        w += gapBetweenPeople(m[i]!, m[i + 1]!) + NODE_W
      }
      return w
    }

    function placeItemAtLeft(item: { members: string[] }, left: number, yPos: number): void {
      const m = item.members
      const n = m.length
      let x = left
      for (let i = 0; i < n; i++) {
        const id = m[i]!
        nodesMap.set(id, { x, y: yPos })
        placedCenterX.set(id, x + NODE_W / 2)
        if (i + 1 < n) {
          x += NODE_W + gapBetweenPeople(id, m[i + 1]!)
        }
      }
      const w = measureItemWidth(m)
      maxX = Math.max(maxX, left + w + PAD_X)
      maxY = Math.max(maxY, yPos + NODE_H + PAD_Y)
    }

    const y = PAD_Y + row * (NODE_H + GAP_Y)

    const anchored = items.filter((it) => Number.isFinite(it.desired))
    const unanchored = items.filter((it) => !Number.isFinite(it.desired))

    anchored.sort((a, b) => b.desired - a.desired)

    let leftEdgeOfBlockToTheRight: number | undefined
    let furthestRight = 0
    for (const item of anchored) {
      const w = measureItemWidth(item.members)
      const idealLeft = item.desired - w / 2
      let left: number
      if (leftEdgeOfBlockToTheRight === undefined) {
        left = Math.max(PAD_X, idealLeft)
      } else {
        const maxLeft = leftEdgeOfBlockToTheRight - GAP_X_FAMILY - w
        left = Math.min(idealLeft, maxLeft)
        left = Math.max(PAD_X, left)
        if (left > maxLeft) left = maxLeft
      }
      placeItemAtLeft(item, left, y)
      furthestRight = Math.max(furthestRight, left + w)
      leftEdgeOfBlockToTheRight = left
    }

    let currentLeft = anchored.length > 0 ? furthestRight + GAP_X : PAD_X

    unanchored.sort((a, b) => a.sortKey.localeCompare(b.sortKey))
    for (let ii = 0; ii < unanchored.length; ii++) {
      const item = unanchored[ii]!
      const w = measureItemWidth(item.members)
      const left = Math.max(currentLeft, PAD_X)
      placeItemAtLeft(item, left, y)
      currentLeft = left + w + GAP_X
    }
  }

  const rfNodes: Node[] = people.map((p) => {
    const pl = nodesMap.get(p.id)
    return {
      id: p.id,
      position: { x: pl?.x ?? 0, y: pl?.y ?? 0 },
      data: { label: labelForPerson(p), person: p },
      style: { width: NODE_W, minHeight: NODE_H },
      type: 'person',
    }
  })

  const parentChildMarkerEnd = {
    type: MarkerType.ArrowClosed,
    width: 10,
    height: 10,
    color: '#475569',
  } as const

  const edges: Edge[] = []
  const pcStyle = { stroke: '#475569', strokeWidth: 2 } as const

  for (const person of people) {
    const childId = person.id
    const plist = parentsByChild.get(childId)
    if (!plist || plist.length === 0) continue
    const parentsPlaced = plist.filter((pid) => nodesMap.has(pid))
    if (parentsPlaced.length === 0) continue

    const sortedByX = [...parentsPlaced].sort(
      (a, b) => (nodesMap.get(a)!.x + NODE_W / 2) - (nodesMap.get(b)!.x + NODE_W / 2),
    )

    if (sortedByX.length === 2) {
      const left = sortedByX[0]!
      const right = sortedByX[1]!
      edges.push({
        id: `pc:${left}:${childId}`,
        source: left,
        target: childId,
        sourceHandle: 'bottom',
        targetHandle: 'top',
        type: 'parentChildMerged',
        style: { ...pcStyle },
        markerEnd: { ...parentChildMarkerEnd },
        data: { coParentId: right },
      })
    } else if (sortedByX.length === 1) {
      const pid = sortedByX[0]!
      edges.push({
        id: `pc:${pid}:${childId}`,
        source: pid,
        target: childId,
        sourceHandle: 'bottom',
        targetHandle: 'top',
        type: 'parentChildMerged',
        style: { ...pcStyle },
        markerEnd: { ...parentChildMarkerEnd },
      })
    } else {
      for (const parentId of sortedByX) {
        edges.push({
          id: `pc:${parentId}:${childId}`,
          source: parentId,
          target: childId,
          sourceHandle: 'bottom',
          targetHandle: 'top',
          type: 'parentChildMerged',
          style: { ...pcStyle },
          markerEnd: { ...parentChildMarkerEnd },
        })
      }
    }
  }

  for (const [a, b] of spousePairs) {
    if (!nodesMap.has(a) || !nodesMap.has(b)) continue
    const pa = nodesMap.get(a)!
    const pb = nodesMap.get(b)!
    const leftId = pa.x <= pb.x ? a : b
    const rightId = pa.x <= pb.x ? b : a
    edges.push({
      id: `sp:${leftId}:${rightId}`,
      source: leftId,
      target: rightId,
      sourceHandle: 'right',
      targetHandle: 'left',
      type: 'straight',
      style: { stroke: '#475569', strokeWidth: 2.75 },
    })
  }

  function shareKnownParent(x: string, y: string): boolean {
    const px = parentsByChild.get(x)
    const py = parentsByChild.get(y)
    if (!px || !py || px.length === 0 || py.length === 0) return false
    const s = new Set(px)
    for (const pid of py) {
      if (s.has(pid)) return true
    }
    return false
  }

  for (const [a, b] of siblingPairs) {
    if (!nodesMap.has(a) || !nodesMap.has(b)) continue
    if (shareKnownParent(a, b)) continue
    const pa = nodesMap.get(a)!
    const pb = nodesMap.get(b)!
    const leftId = pa.x <= pb.x ? a : b
    const rightId = pa.x <= pb.x ? b : a
    edges.push({
      id: `si:${leftId}:${rightId}`,
      source: leftId,
      target: rightId,
      sourceHandle: 'right',
      targetHandle: 'left',
      type: 'straight',
      style: { stroke: '#0d9488', strokeWidth: 1.5, strokeDasharray: '6 4' },
    })
  }

  return { nodes: rfNodes, edges, width: Math.max(600, maxX), height: Math.max(400, maxY) }
}
