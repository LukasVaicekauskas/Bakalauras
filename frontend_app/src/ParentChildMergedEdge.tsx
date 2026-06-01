import { BaseEdge, type EdgeProps, useInternalNode, Position } from '@xyflow/react'

const MERGE_BELOW = 14
const FORK_FRAC = 0.42

type RFInternalNode = NonNullable<ReturnType<typeof useInternalNode>>

/** True bottom source anchor: matches React Flow handle geometry (not box height, which can lag content). */
function bottomSourceHandleAbsolute(node: RFInternalNode): { x: number; y: number } | null {
  const { x: nax, y: nay } = node.internals.positionAbsolute
  const list = node.internals.handleBounds?.source
  if (!list?.length) return null
  const h =
    list.find((b) => b.position === Position.Bottom) ??
    list.find((b) => (b.id ?? '') === 'bottom')
  if (!h) return null
  return { x: nax + h.x + h.width / 2, y: nay + h.y + h.height / 2 }
}

function measuredBoxBottomCenter(node: RFInternalNode): { x: number; y: number } {
  const { positionAbsolute } = node.internals
  const w = node.measured.width ?? 140
  const h = node.measured.height ?? 128
  return { x: positionAbsolute.x + w / 2, y: positionAbsolute.y + h }
}

/**
 * Parent → child edge: optional co-parent so two parents share one trunk to each child.
 * Arrow at the child end indicates direction (ancestors above, descendants below).
 */
export function ParentChildMergedEdge({
  id,
  source,
  sourceX,
  sourceY,
  targetX,
  targetY,
  style,
  markerEnd,
  data,
}: EdgeProps) {
  const coParentId = (data as { coParentId?: string } | undefined)?.coParentId
  const sourceNode = useInternalNode(source)
  const coNode = useInternalNode(coParentId ?? '__ft_parent_child_no_coparent__')

  const handleFallback = { x: sourceX, y: sourceY }
  const srcAnchor =
    sourceNode && sourceNode.id === source
      ? (bottomSourceHandleAbsolute(sourceNode) ?? handleFallback)
      : handleFallback
  const { x: sx, y: sy } = srcAnchor

  const co =
    coParentId && coNode && coNode.id === coParentId
      ? (bottomSourceHandleAbsolute(coNode) ?? measuredBoxBottomCenter(coNode))
      : null

  let path: string
  if (co) {
    const { x: cx, y: cy } = co
    const mergeY = Math.max(sy, cy) + MERGE_BELOW
    const trunkX = (sx + cx) / 2
    const forkY = mergeY + (targetY - mergeY) * FORK_FRAC
    path = [
      `M ${sx} ${sy} L ${sx} ${mergeY} L ${cx} ${mergeY}`,
      `M ${cx} ${cy} L ${cx} ${mergeY}`,
      `M ${trunkX} ${mergeY} L ${trunkX} ${forkY} L ${targetX} ${forkY} L ${targetX} ${targetY}`,
    ].join(' ')
  } else {
    const midY = sourceY + (targetY - sourceY) * FORK_FRAC
    path = `M ${sourceX} ${sourceY} L ${sourceX} ${midY} L ${targetX} ${midY} L ${targetX} ${targetY}`
  }

  return <BaseEdge id={id} path={path} style={style} markerEnd={markerEnd} />
}
