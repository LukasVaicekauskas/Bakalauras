import * as api from './api'
import type { Person, Relationship } from './types'
import { displayName } from './types'
import { validateParentChildLink, validateSiblingLink, validateSpouseLink } from './relationshipRules'

export function LinkTwoPeopleDialog({
  treeId,
  open,
  a,
  b,
  relationships,
  onClose,
  onDone,
  onError,
}: {
  treeId: string
  open: boolean
  a: Person
  b: Person
  relationships: Relationship[]
  onClose: () => void
  onDone: () => Promise<void>
  onError: (msg: string | null) => void
}) {
  if (!open) return null

  const na = displayName(a)
  const nb = displayName(b)

  const run = async (fn: () => Promise<void>) => {
    onError(null)
    try {
      await fn()
      await onDone()
      onClose()
    } catch (e) {
      onError(e instanceof Error ? e.message : String(e))
    }
  }

  const onLink = (fn: () => Promise<void>, msg: string | null) => {
    if (msg) {
      onError(msg)
      return
    }
    void run(fn)
  }

  return (
    <div
      className="fixed inset-0 z-[60] flex items-center justify-center bg-slate-900/45 px-4 py-8 backdrop-blur-[1px]"
      role="dialog"
      aria-modal="true"
      aria-labelledby="link-two-title"
    >
      <div className="ft-card w-full max-w-md shadow-2xl">
        <h2 id="link-two-title" className="text-lg font-semibold text-slate-900">
          Susieti du asmenis
        </h2>
        <p className="mt-2 text-sm text-slate-600">
          Pasirinkite, kaip <strong className="text-slate-800">{na}</strong> ir{' '}
          <strong className="text-slate-800">{nb}</strong> yra susiję.
        </p>

        <div className="mt-4 flex flex-col gap-2">
          <button
            type="button"
            className="ft-btn-secondary w-full justify-center py-2.5 text-sm"
            onClick={() =>
              onLink(
                () => api.links.spouse(treeId, a.id, b.id),
                validateSpouseLink(a.id, b.id, relationships),
              )
            }
          >
            Sutuoktiniai / partneriai
          </button>

          <button
            type="button"
            className="ft-btn-secondary w-full justify-center py-2.5 text-sm"
            onClick={() =>
              onLink(
                () => api.links.sibling(treeId, a.id, b.id),
                validateSiblingLink(a.id, b.id, relationships),
              )
            }
          >
            Broliai / seserys
          </button>

          <button
            type="button"
            className="ft-btn-secondary w-full justify-center py-2.5 text-sm"
            onClick={() =>
              onLink(
                () => api.links.motherChild(treeId, a.id, b.id),
                validateParentChildLink(a.id, b.id, relationships),
              )
            }
          >
            {na} – {nb} motina
          </button>

          <button
            type="button"
            className="ft-btn-secondary w-full justify-center py-2.5 text-sm"
            onClick={() =>
              onLink(
                () => api.links.fatherChild(treeId, a.id, b.id),
                validateParentChildLink(a.id, b.id, relationships),
              )
            }
          >
            {na} – {nb} tėvas
          </button>

          <button
            type="button"
            className="ft-btn-secondary w-full justify-center py-2.5 text-sm"
            onClick={() =>
              onLink(
                () => api.links.motherChild(treeId, b.id, a.id),
                validateParentChildLink(b.id, a.id, relationships),
              )
            }
          >
            {nb} – {na} motina
          </button>

          <button
            type="button"
            className="ft-btn-secondary w-full justify-center py-2.5 text-sm"
            onClick={() =>
              onLink(
                () => api.links.fatherChild(treeId, b.id, a.id),
                validateParentChildLink(b.id, a.id, relationships),
              )
            }
          >
            {nb} – {na} tėvas
          </button>

          <button type="button" className="ft-btn w-full justify-center py-2.5 text-sm" onClick={() => onClose()}>
            Atšaukti
          </button>
        </div>
      </div>
    </div>
  )
}
