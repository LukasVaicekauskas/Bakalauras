import type { Person } from './types'
import { displayName } from './types'
import { useGraphQuickLink } from './GraphQuickLinkContext'

export function PeopleListRow({
  person,
  selected,
  onSelect,
}: {
  person: Person
  selected: boolean
  onSelect: () => void
}) {
  const { pendingFromId, startLinkFrom } = useGraphQuickLink()
  const isPending = pendingFromId === person.id
  return (
    <li className="flex items-stretch gap-0.5">
      <button
        type="button"
        onClick={onSelect}
        className={`min-w-0 flex-1 cursor-pointer rounded-l-md border border-r-0 border-slate-200 bg-white px-2 py-1.5 text-left text-sm shadow-sm transition hover:bg-slate-50 ${
          selected ? 'border-emerald-300 bg-emerald-50 font-medium text-emerald-950' : 'text-slate-800'
        }`}
      >
        <span className="block truncate">{displayName(person)}</span>
      </button>
      <button
        type="button"
        className={`ft-btn-icon shrink-0 rounded-l-none rounded-r-md px-0 ${isPending ? 'ft-btn-icon-active' : ''}`}
        title="Pradėti susiejimą – spustelėkite kitą asmenį arba vilkite ryšį tarp rankenėlių"
        aria-label={`Susieti ${displayName(person)} su kitu asmeniu`}
        onClick={(e) => {
          e.preventDefault()
          startLinkFrom(person.id)
        }}
      >
        +
      </button>
    </li>
  )
}
