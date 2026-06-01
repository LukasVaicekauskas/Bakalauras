import { Handle, Position, type NodeProps } from '@xyflow/react'
import type { Person } from './types'
import { useGraphQuickLink } from './GraphQuickLinkContext'

function profileImageSrc(photoPath: string): string | null {
  const p = photoPath.trim()
  if (!p) return null
  if (p.startsWith('/api/') || p.startsWith('http://') || p.startsWith('https://')) return p
  return null
}

function avatarInitials(person: Person, label: string): string {
  const g = person.given_name?.trim()
  const f = person.family_name?.trim()
  const letters = `${g?.[0] ?? ''}${f?.[0] ?? ''}`
  if (letters) return letters.toUpperCase()
  const t = label.trim()
  if (t.length >= 2) return t.slice(0, 2).toUpperCase()
  if (t.length === 1) return t.toUpperCase()
  return '?'
}

export function PersonNode({ data, selected }: NodeProps) {
  const d = data as { label: string; person: Person }
  const img = profileImageSrc(d.person.photo_path ?? '')
  const { pendingFromId, startLinkFrom } = useGraphQuickLink()
  const isLinkSource = pendingFromId === d.person.id

  return (
    <div
      className={`relative min-w-[120px] max-w-[140px] rounded-lg px-2.5 pb-2 pt-2 text-center text-[13px] shadow-sm ${
        isLinkSource
          ? 'ring-2 ring-amber-400 ring-offset-2 ring-offset-white'
          : ''
      } ${
        selected
          ? 'border-2 border-emerald-600 bg-white shadow-md shadow-emerald-900/10'
          : 'border border-slate-200 bg-white'
      }`}
    >
      <button
        type="button"
        className={`ft-btn-icon absolute -right-1 -top-1 z-10 h-7 w-7 p-0 ${isLinkSource ? 'ft-btn-icon-active' : ''}`}
        title="Susieti su kitu asmeniu – spustelėkite kitą asmenį arba vilkite ryšį tarp rankenėlių"
        aria-label="Pradėti susiejimą nuo šio asmens"
        onPointerDown={(e) => e.stopPropagation()}
        onMouseDown={(e) => e.stopPropagation()}
        onClick={(e) => {
          e.stopPropagation()
          startLinkFrom(d.person.id)
        }}
      >
        +
      </button>
      <Handle id="top" type="target" position={Position.Top} isConnectable />
      <Handle id="left" type="target" position={Position.Left} isConnectable />
      <div className="mb-1.5 flex h-14 w-full items-center justify-center overflow-hidden rounded-md bg-slate-100">
        {img ? (
          <img
            src={img}
            alt=""
            className="max-h-full max-w-full object-contain"
            loading="lazy"
            decoding="async"
          />
        ) : (
          <div className="flex h-full w-full items-center justify-center bg-gradient-to-br from-slate-100 to-slate-200 text-[15px] font-semibold tracking-wide text-slate-500">
            {avatarInitials(d.person, d.label)}
          </div>
        )}
      </div>
      <div className="break-words font-medium leading-snug text-slate-800">{d.label}</div>
      <Handle id="right" type="source" position={Position.Right} isConnectable />
      <Handle id="bottom" type="source" position={Position.Bottom} isConnectable />
    </div>
  )
}
