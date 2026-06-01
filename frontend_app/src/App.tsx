import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import {
  Background,
  Controls,
  ConnectionMode,
  MiniMap,
  ReactFlow,
  useEdgesState,
  useNodesState,
  type Connection,
  type EdgeTypes,
  type NodeTypes,
} from '@xyflow/react'
import '@xyflow/react/dist/style.css'

import * as api from './api'
import { FitViewOnChange } from './FitViewOnChange'
import { buildFamilyTreeLayout } from './layoutFamilyTree'
import type { Person, Relationship } from './types'
import {
  defaultNewTreeNameFromGedcomFile,
  EVENT_TYPE_OPTIONS,
  eventTypeLabel,
  formatGedcomImportNotice,
  parseDateInputUtc,
  patchDateFromInput,
  toDateInput,
  yearsOldOn,
} from './appUiUtils'
import { GraphQuickLinkProvider } from './GraphQuickLinkContext'
import { LinkTwoPeopleDialog } from './LinkTwoPeopleDialog'
import { PeopleListRow } from './PeopleListRow'
import { ParentChildMergedEdge } from './ParentChildMergedEdge'
import { PersonNode } from './PersonNode'
import { displayName } from './types'
import { validateParentChildLink, validateSiblingLink, validateSpouseLink } from './relationshipRules'

const nodeTypes = { person: PersonNode } satisfies NodeTypes
const edgeTypes = { parentChildMerged: ParentChildMergedEdge } satisfies EdgeTypes

function AuthScreen({ onDone }: { onDone: (u: api.User) => void }) {
  const [login, setLogin] = useState('')
  const [password, setPassword] = useState('')
  const [passwordRepeat, setPasswordRepeat] = useState('')
  const [mode, setMode] = useState<'login' | 'register'>('login')
  const [err, setErr] = useState<string | null>(null)
  return (
    <div className="flex min-h-full flex-col items-center justify-center bg-gradient-to-br from-emerald-50 via-slate-50 to-sky-50 px-4 py-12">
      <div className="ft-card w-full max-w-md">
        <div className="mb-6 text-center">
          <div className="mx-auto mb-3 flex h-12 w-12 items-center justify-center rounded-xl bg-emerald-700 text-xl text-white shadow-lg shadow-emerald-700/25">
            ◆
          </div>
          <h1 className="text-2xl font-semibold tracking-tight text-slate-900">Šeimos medžio kūrimas</h1>
          <p className="mt-1 text-sm text-slate-500">
            {mode === 'login' ? 'Prisijunkite, norėdami tęsti.' : 'Sukurkite paskyrą.'}
          </p>
        </div>
        {err && (
          <div className="mb-4 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-800">{err}</div>
        )}
        <label className="mb-3 flex flex-col gap-1.5 text-sm font-medium text-slate-700">
          Vartotojo vardas
          <input
            type="text"
            autoComplete="username"
            value={login}
            onChange={(e) => setLogin(e.target.value)}
            className="ft-input"
          />
        </label>
        <label
          className={`flex flex-col gap-1.5 text-sm font-medium text-slate-700 ${mode === 'register' ? 'mb-3' : 'mb-4'}`}
        >
          Slaptažodis (mažiausiai 8 simboliai)
          <input
            type="password"
            autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            className="ft-input"
          />
        </label>
        {mode === 'register' && (
          <label className="mb-6 flex flex-col gap-1.5 text-sm font-medium text-slate-700">
            Pakartokite slaptažodį
            <input
              type="password"
              autoComplete="new-password"
              value={passwordRepeat}
              onChange={(e) => setPasswordRepeat(e.target.value)}
              className="ft-input"
            />
          </label>
        )}
        <div className="flex flex-wrap items-center gap-3">
          <button
            type="button"
            className="ft-btn-primary min-w-[7rem]"
            onClick={async () => {
              setErr(null)
              try {
                const name = login.trim()
                if (mode === 'register' && password !== passwordRepeat) {
                  setErr('Slaptažodžiai nesutampa.')
                  return
                }
                const u =
                  mode === 'login'
                    ? await api.login(name, password)
                    : await api.register(name, password, passwordRepeat)
                onDone(u)
              } catch (e) {
                setErr(e instanceof Error ? e.message : String(e))
              }
            }}
          >
            {mode === 'login' ? 'Prisijungti' : 'Registruotis'}
          </button>
          <button
            type="button"
            className="ft-btn-ghost text-sm"
            onClick={() => {
              setMode(mode === 'login' ? 'register' : 'login')
              setErr(null)
              setPasswordRepeat('')
            }}
          >
            {mode === 'login' ? 'Neturite paskyros? Registruotis' : 'Jau turite paskyrą? Prisijungti'}
          </button>
        </div>
      </div>
    </div>
  )
}

function TreePickerScreen({
  trees,
  onSelect,
  onLogout,
  refreshTrees,
}: {
  trees: api.FamilyTree[]
  onSelect: (id: string) => void
  onLogout: () => void
  refreshTrees: () => Promise<void>
}) {
  const [name, setName] = useState('')
  const [err, setErr] = useState<string | null>(null)
  const [busy, setBusy] = useState<{ id: string; kind: 'delete' | 'rename' } | null>(null)
  return (
    <div className="min-h-full bg-gradient-to-br from-emerald-50 via-slate-50 to-sky-50 px-4 py-10">
      <div className="mx-auto max-w-lg">
        <h1 className="text-2xl font-semibold tracking-tight text-slate-900">Jūsų šeimos medžiai</h1>
        <p className="mt-1 text-sm text-slate-500">
          Pasirinkite medį redagavimui arba sukurkite naują. Kiekvienas medis priklauso tik jūsų paskyrai.
        </p>
        {err && (
          <div className="mt-4 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-800">{err}</div>
        )}
        <ul className="mt-6 list-none space-y-2 p-0">
        {trees.map((t) => (
          <li key={t.id} className="flex gap-2">
            <button
              type="button"
              onClick={() => onSelect(t.id)}
              disabled={busy !== null}
              className="min-w-0 flex-1 rounded-xl border border-slate-200/90 bg-white px-3 py-2.5 text-left shadow-sm transition hover:border-emerald-300 hover:shadow-md disabled:cursor-not-allowed disabled:opacity-60"
            >
              <strong className="text-slate-900">{t.name || 'Be pavadinimo'}</strong>
              <div className="truncate font-mono text-[11px] text-slate-400">{t.id}</div>
            </button>
            <button
              type="button"
              title="Pervadinti šį medį"
              disabled={busy !== null}
              className="ft-btn-secondary shrink-0 px-2.5 text-xs"
              onClick={async () => {
                const suggested = t.name?.trim() || 'Mano šeimos medis'
                const next = window.prompt('Naujas medžio pavadinimas', suggested)
                if (next === null) return
                const trimmed = next.trim()
                if (!trimmed) {
                  setErr('Medžio pavadinimas negali būti tuščias.')
                  return
                }
                setErr(null)
                setBusy({ id: t.id, kind: 'rename' })
                try {
                  await api.patchTree(t.id, trimmed)
                  await refreshTrees()
                } catch (e) {
                  setErr(e instanceof Error ? e.message : String(e))
                } finally {
                  setBusy(null)
                }
              }}
            >
              {busy?.id === t.id && busy.kind === 'rename' ? '…' : 'Pervadinti'}
            </button>
            <button
              type="button"
              title="Ištrinti this tree"
              disabled={busy !== null}
              className="ft-btn-danger shrink-0 px-2.5 text-xs"
              onClick={async () => {
                const label = t.name || 'Be pavadinimo'
                if (
                  !confirm(
                    `Ištrinti „${label}“? Visi šio medžio asmenys, ryšiai ir medija bus visam laikui pašalinti.`,
                  )
                ) {
                  return
                }
                setErr(null)
                setBusy({ id: t.id, kind: 'delete' })
                try {
                  await api.deleteTree(t.id)
                  await refreshTrees()
                } catch (e) {
                  setErr(e instanceof Error ? e.message : String(e))
                } finally {
                  setBusy(null)
                }
              }}
            >
              {busy?.id === t.id && busy.kind === 'delete' ? '…' : 'Ištrinti'}
            </button>
          </li>
        ))}
      </ul>
      <div className="mt-8 rounded-2xl border border-slate-200/90 bg-white/80 p-4 shadow-lg shadow-slate-900/5 backdrop-blur-sm">
        <div className="mb-2 text-sm font-semibold text-slate-800">Naujas medis</div>
        <input
          placeholder="Medžio pavadinimas"
          value={name}
          onChange={(e) => setName(e.target.value)}
          className="ft-input mb-3"
        />
        <button
          type="button"
          className="ft-btn-primary w-full sm:w-auto"
          onClick={async () => {
            setErr(null)
            try {
              const t = await api.createTree(name.trim() || 'Mano šeimos medis')
              await refreshTrees()
              onSelect(t.id)
            } catch (e) {
              setErr(e instanceof Error ? e.message : String(e))
            }
          }}
        >
          Sukurti ir atidaryti
        </button>
      </div>
      <p className="mt-8">
        <button type="button" className="ft-btn-ghost text-sm text-slate-500" onClick={() => void onLogout()}>
          Atsijungti
        </button>
      </p>
      </div>
    </div>
  )
}

export default function App() {
  const [sessionChecked, setSessionChecked] = useState(false)
  const [user, setUser] = useState<api.User | null>(null)
  const [trees, setTrees] = useState<api.FamilyTree[]>([])
  const [treeId, setTreeId] = useState<string | null>(null)

  const [people, setPeople] = useState<Person[]>([])
  const [relationships, setRelationships] = useState<Relationship[]>([])
  const [search, setSearch] = useState('')
  const [selected, setSelected] = useState<Person | null>(null)
  const [err, setErr] = useState<string | null>(null)
  const [notice, setNotice] = useState<string | null>(null)
  const [deletingTree, setDeletingTree] = useState(false)
  const gedcomInputRef = useRef<HTMLInputElement>(null)
  const [gedcomImportDialog, setGedcomImportDialog] = useState<{ file: File } | null>(null)
  const [gedcomImportNewTreeName, setGedcomImportNewTreeName] = useState('')
  const [gedcomImportBusy, setGedcomImportBusy] = useState(false)
  const [pendingFromId, setPendingFromId] = useState<string | null>(null)
  const [linkPair, setLinkPair] = useState<{ from: string; to: string } | null>(null)
  useEffect(() => {
    void api
      .fetchMe()
      .then((u) => {
        setUser(u)
      })
      .catch(() => {
        setUser(null)
      })
      .finally(() => {
        setSessionChecked(true)
      })
  }, [])

  useEffect(() => {
    if (!user) return
    void api.fetchTrees().then(setTrees).catch(() => setTrees([]))
  }, [user])

  const refreshTrees = useCallback(async () => {
    if (!user) return
    setTrees(await api.fetchTrees())
  }, [user])

  const load = useCallback(async () => {
    if (!treeId) return
    setErr(null)
    try {
      const [p, r] = await Promise.all([api.fetchPeople(treeId), api.fetchRelationships(treeId)])
      setPeople(p)
      setRelationships(r)
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    }
  }, [treeId])

  const runGedcomImport = useCallback(
    async (targetTreeId: string, file: File) => {
      const st = await api.importGedcom(targetTreeId, file)
      if (st.errors?.length) {
        console.warn('GEDCOM import messages', st.errors)
      }
      setNotice(formatGedcomImportNotice(st))
      if (targetTreeId !== treeId) {
        setTreeId(targetTreeId)
      } else {
        await load()
      }
      await refreshTrees()
    },
    [treeId, load, refreshTrees],
  )

  const selectPerson = useCallback(
    async (id: string) => {
      if (!treeId) return
      setErr(null)
      try {
        const p = await api.fetchPerson(treeId, id)
        setSelected(p)
        setPeople((prev) => {
          const i = prev.findIndex((x) => x.id === p.id)
          if (i < 0) return [...prev, p]
          const next = [...prev]
          next[i] = p
          return next
        })
      } catch (e) {
        setErr(e instanceof Error ? e.message : String(e))
      }
    },
    [treeId],
  )

  useEffect(() => {
    void load()
  }, [load])

  useEffect(() => {
    setSelected(null)
  }, [treeId])

  useEffect(() => {
    setSelected((cur) => {
      if (!cur) return cur
      const next = people.find((p) => p.id === cur.id)
      return next ?? null
    })
  }, [people])

  const layout = useMemo(
    () => buildFamilyTreeLayout(people, relationships),
    [people, relationships],
  )

  const [nodes, setNodes, onNodesChange] = useNodesState(layout.nodes)
  const [edges, setEdges, onEdgesChange] = useEdgesState(layout.edges)

  useEffect(() => {
    setNodes(layout.nodes)
    setEdges(layout.edges)
  }, [layout, setNodes, setEdges])

  const graphTick = useMemo(
    () => `${people.length}:${relationships.length}:${layout.width}:${layout.height}`,
    [people.length, relationships.length, layout.width, layout.height],
  )

  const treeDataRevision = `${treeId ?? ''}:${people.length}:${relationships.length}`

  const filteredPeople = useMemo(() => {
    const q = search.trim().toLowerCase()
    if (!q) return people
    return people.filter((p) => {
      if (displayName(p).toLowerCase().includes(q)) return true
      return (p.notes ?? '').toLowerCase().includes(q)
    })
  }, [people, search])

  const linkPairPeople = useMemo(() => {
    if (!linkPair) return null
    const pa = people.find((p) => p.id === linkPair.from)
    const pb = people.find((p) => p.id === linkPair.to)
    if (!pa || !pb) return null
    return { a: pa, b: pb }
  }, [linkPair, people])

  const graphLinkValue = useMemo(
    () => ({
      pendingFromId,
      startLinkFrom: (id: string) => {
        setPendingFromId((prev) => (prev === id ? null : id))
      },
      cancelPending: () => setPendingFromId(null),
    }),
    [pendingFromId],
  )

  const resolvePersonPick = useCallback(
    (id: string) => {
      if (pendingFromId && pendingFromId !== id) {
        setLinkPair({ from: pendingFromId, to: id })
        setPendingFromId(null)
        void selectPerson(id)
        return
      }
      void selectPerson(id)
    },
    [pendingFromId, selectPerson],
  )

  const onNodeClick = useCallback(
    (_: import('react').MouseEvent, node: { id: string }) => {
      resolvePersonPick(node.id)
    },
    [resolvePersonPick],
  )

  const onConnect = useCallback((c: Connection) => {
    if (!c.source || !c.target || c.source === c.target) return
    setLinkPair({ from: c.source, to: c.target })
    setPendingFromId(null)
  }, [])

  if (!sessionChecked) {
    return (
      <div className="flex min-h-full items-center justify-center bg-slate-50">
        <div className="flex items-center gap-3 rounded-xl border border-slate-200 bg-white px-6 py-4 text-sm text-slate-600 shadow-sm">
          <span className="h-4 w-4 animate-spin rounded-full border-2 border-emerald-600 border-t-transparent" aria-hidden />
          Įkeliama…
        </div>
      </div>
    )
  }
  if (!user) {
    return <AuthScreen onDone={setUser} />
  }
  if (!treeId) {
    return (
      <TreePickerScreen
        trees={trees}
        onSelect={setTreeId}
        refreshTrees={refreshTrees}
        onLogout={async () => {
          await api.logout()
          setUser(null)
          setTrees([])
        }}
      />
    )
  }

  const activeTreeLabel = trees.find((t) => t.id === treeId)?.name ?? 'Šeimos medis'

  return (
    <div className="flex h-dvh min-h-0 flex-col bg-slate-50 font-sans text-slate-900">
      <header className="flex shrink-0 flex-wrap items-center gap-2 border-b border-slate-200/90 bg-white/95 px-3 py-2.5 text-sm shadow-sm backdrop-blur-sm">
        <span className="text-slate-500">{user.username}</span>
        <span className="text-slate-300">·</span>
        <strong className="font-semibold text-slate-800">{activeTreeLabel}</strong>
        <button type="button" className="ft-btn-secondary text-xs" onClick={() => setTreeId(null)}>
          Keisti medį
        </button>
        <button
          type="button"
          className="ft-btn-danger text-xs"
          disabled={deletingTree}
          onClick={async () => {
            if (!treeId) return
            const label = activeTreeLabel
            if (
              !confirm(
                `Ištrinti „${label}“? Visi šio medžio asmenys, ryšiai ir medija bus visam laikui pašalinti.`,
              )
            ) {
              return
            }
            setErr(null)
            setDeletingTree(true)
            try {
              await api.deleteTree(treeId)
              setPeople([])
              setRelationships([])
              setTreeId(null)
              await refreshTrees()
            } catch (e) {
              setErr(e instanceof Error ? e.message : String(e))
            } finally {
              setDeletingTree(false)
            }
          }}
        >
          {deletingTree ? 'Trinama…' : 'Ištrinti medį'}
        </button>
        <div className="ml-auto flex items-center gap-2">
          <button
            type="button"
            className="ft-btn-ghost text-xs text-slate-600"
            onClick={async () => {
              await api.logout()
              setUser(null)
              setTreeId(null)
              setTrees([])
            }}
          >
            Atsijungti
          </button>
        </div>
      </header>

      {/* Veiksmai separate from the graph - full-width toolbar */}
      <div className="flex shrink-0 flex-wrap items-center gap-2 border-b border-slate-200 bg-white px-3 py-2">
        <span className="mr-1 text-xs font-medium uppercase tracking-wide text-slate-400">Veiksmai</span>
        <button
          type="button"
          className="ft-btn-primary text-xs"
          onClick={async () => {
            try {
              await api.createPerson(treeId, {
                given_name: 'Naujas',
                family_name: 'Asmuo',
                gender: 0,
              })
              await load()
            } catch (e) {
              setErr(e instanceof Error ? e.message : String(e))
            }
          }}
        >
          Pridėti asmenį
        </button>
        <button
          type="button"
          className="ft-btn-secondary text-xs"
          onClick={() => void load()}
          title="Perkrauti asmenis ir ryšius"
        >
          Atnaujinti
        </button>
        <button
          type="button"
          className="ft-btn-danger text-xs"
          disabled={!selected}
          onClick={async () => {
            if (!selected) return
            if (!confirm(`Ištrinti ${displayName(selected)}?`)) return
            try {
              await api.deletePerson(treeId, selected.id)
              setSelected(null)
              await load()
            } catch (e) {
              setErr(e instanceof Error ? e.message : String(e))
            }
          }}
        >
          Ištrinti asmenį
        </button>
        <button
          type="button"
          className="ft-btn-secondary text-xs"
          onClick={async () => {
            setErr(null)
            setNotice(null)
            try {
              await api.exportGedcom(treeId)
              setNotice('GEDCOM failas atsisiųstas.')
            } catch (e) {
              setErr(e instanceof Error ? e.message : String(e))
            }
          }}
        >
          Eksportuoti GEDCOM
        </button>
        <input
          ref={gedcomInputRef}
          type="file"
          accept=".ged,.GED,text/plain"
          className="hidden"
          onChange={(e) => {
            const f = e.target.files?.[0]
            e.target.value = ''
            if (!f) return
            setErr(null)
            setNotice(null)
            const hasData =
              people.length > 0 || relationships.length > 0
            if (!hasData) {
              void (async () => {
                try {
                  await runGedcomImport(treeId, f)
                } catch (err) {
                  setErr(err instanceof Error ? err.message : String(err))
                }
              })()
              return
            }
            setGedcomImportNewTreeName(defaultNewTreeNameFromGedcomFile(f))
            setGedcomImportDialog({ file: f })
          }}
        />
        <button type="button" className="ft-btn-secondary text-xs" onClick={() => gedcomInputRef.current?.click()}>
          Importuoti GEDCOM
        </button>
      </div>

      {gedcomImportDialog && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 px-4 py-8 backdrop-blur-[1px]"
          role="dialog"
          aria-modal="true"
          aria-labelledby="gedcom-import-dialog-title"
        >
          <div className="ft-card max-h-[min(90vh,520px)] w-full max-w-lg overflow-y-auto shadow-xl">
            <h2 id="gedcom-import-dialog-title" className="text-lg font-semibold text-slate-900">
              Importuoti GEDCOM į naują medį?
            </h2>
            <p className="mt-1 text-sm text-slate-500">
              Failas: <span className="font-mono text-slate-700">{gedcomImportDialog.file.name}</span>
            </p>
            <p className="mt-3 text-sm text-slate-600">
              <strong className="text-slate-800">{activeTreeLabel}</strong> jau turi asmenų ar ryšių.
              GEDCOM galima importuoti tik į tuščią medį – sukurkite naują medį su šiuo failu.
            </p>
            <div className="mt-5 flex flex-col gap-3">
              <div className="rounded-lg border border-emerald-200/80 bg-emerald-50/80 px-3 py-2.5">
                <label className="block text-sm text-slate-700">
                  Medžio pavadinimas
                  <input
                    type="text"
                    className="ft-input mt-1 w-full"
                    value={gedcomImportNewTreeName}
                    onChange={(e) => setGedcomImportNewTreeName(e.target.value)}
                    disabled={gedcomImportBusy}
                    placeholder="pvz. Jonaičių šeima · importas"
                  />
                </label>
                <button
                  type="button"
                  className="ft-btn-primary mt-3 w-full sm:w-auto"
                  disabled={gedcomImportBusy}
                  onClick={() => {
                    void (async () => {
                      setGedcomImportBusy(true)
                      setErr(null)
                      try {
                        const name = gedcomImportNewTreeName.trim() || 'Importuotas medis'
                        const t = await api.createTree(name)
                        await runGedcomImport(t.id, gedcomImportDialog.file)
                        setGedcomImportDialog(null)
                      } catch (err) {
                        setErr(err instanceof Error ? err.message : String(err))
                      } finally {
                        setGedcomImportBusy(false)
                      }
                    })()
                  }}
                >
                  {gedcomImportBusy ? 'Vykdoma…' : 'Sukurti medį ir importuoti'}
                </button>
              </div>
            </div>
            <div className="mt-6 flex justify-end">
              <button
                type="button"
                className="ft-btn-ghost text-sm text-slate-600"
                disabled={gedcomImportBusy}
                onClick={() => setGedcomImportDialog(null)}
              >
                Atšaukti
              </button>
            </div>
          </div>
        </div>
      )}

      <GraphQuickLinkProvider value={graphLinkValue}>
      <div className="flex min-h-0 flex-1">
        {/* Asmenys list only - no graph controls here */}
        <aside className="flex min-h-0 w-[240px] shrink-0 flex-col gap-2 border-r border-slate-200/90 bg-slate-100/80 p-2">
          <div className="text-xs font-semibold text-slate-600">Asmenys</div>
          <input
            placeholder="Ieškoti vardo ar pastabų"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            className="ft-input py-1.5 text-xs"
          />
          <ul className="min-h-0 flex-1 list-none space-y-1 overflow-auto rounded-lg border border-slate-200 bg-slate-50/50 p-1 shadow-sm">
            {filteredPeople.length === 0 ? (
              <li className="px-2 py-3 text-center text-xs text-slate-400">Dar nėra asmenų – naudokite Pridėti asmenį</li>
            ) : (
              filteredPeople.map((p) => (
                <PeopleListRow
                  key={p.id}
                  person={p}
                  selected={selected?.id === p.id}
                  onSelect={() => resolvePersonPick(p.id)}
                />
              ))
            )}
          </ul>
        </aside>

        {/* Graph-only region - explicit height for React Flow */}
        <main className="relative flex min-h-0 min-w-0 flex-1 flex-col bg-slate-100">
          {(err || notice) && (
            <div className="shrink-0 border-b border-slate-200">
              {err && (
                <div className="border-b border-red-200 bg-red-50 px-3 py-2 text-sm text-red-800">{err}</div>
              )}
              {notice && !err && (
                <div className="border-b border-emerald-200 bg-emerald-50 px-3 py-2 text-sm text-emerald-900">
                  {notice}
                </div>
              )}
            </div>
          )}
          <div className="relative min-h-0 flex-1">
            {pendingFromId && (
              <div className="absolute left-1/2 top-2 z-20 flex max-w-[min(40rem,96vw)] -translate-x-1/2 flex-wrap items-center gap-2 rounded-lg border border-amber-400/90 bg-amber-50 px-3 py-2 text-xs text-amber-950 shadow-md">
                <span>
                  Susiejama nuo{' '}
                  <strong>
                    {(() => {
                      const pr = people.find((x) => x.id === pendingFromId)
                      return pr ? displayName(pr) : '…'
                    })()}
                  </strong>
                  {' – '}
                  spustelėkite kitą asmenį arba vilkite ryšį tarp dviejų asmenų.
                </span>
                <button
                  type="button"
                  className="ft-btn-secondary shrink-0 py-1 text-xs"
                  onClick={() => setPendingFromId(null)}
                >
                  Atšaukti
                </button>
              </div>
            )}
            <ReactFlow
              className="h-full w-full bg-white"
              nodes={nodes}
              edges={edges}
              onNodesChange={onNodesChange}
              onEdgesChange={onEdgesChange}
              onNodeClick={onNodeClick}
              onConnect={onConnect}
              nodeTypes={nodeTypes}
              edgeTypes={edgeTypes}
              minZoom={0.04}
              maxZoom={1.5}
              nodesConnectable
              connectionMode={ConnectionMode.Loose}
              connectionLineStyle={{ stroke: '#059669', strokeWidth: 2 }}
              proOptions={{ hideAttribution: true }}
            >
              <FitViewOnChange tick={graphTick} />
              <Background color="#e2e8f0" gap={20} />
              <Controls />
              <MiniMap />
            </ReactFlow>
            {people.length === 0 && (
              <div className="pointer-events-none absolute inset-0 flex items-center justify-center p-6">
                <p className="max-w-sm rounded-xl border border-slate-200 bg-white/95 px-4 py-3 text-center text-sm text-slate-600 shadow-lg">
                  Tuščias medis – spustelėkite <strong className="text-slate-800">Pridėti asmenį</strong> viršuje, tada naudokite{' '}
                  <strong className="text-slate-800">+</strong> ir antrą paspaudimą arba vilkite ryšį tarp asmenų diagramoje,
                  kad pridėtumėte ryšius.
                </p>
              </div>
            )}
          </div>
        </main>

        <aside className="w-[300px] shrink-0 overflow-auto border-l border-slate-200/90 bg-slate-50/80 p-3">
          {!selected ? (
            <p className="text-sm leading-relaxed text-slate-600">
              Pasirinkite asmenį iš sąrašo ar diagramos arba naudokite <strong className="text-slate-800">+</strong>, kad susietumėte du
              asmenis. Tėvų, vaikų, sutuoktinių ir brolių/seserų informacija rodoma čia pasirinkus asmenį.
            </p>
          ) : (
            <PersonEditor
              key={selected.id}
              treeId={treeId}
              person={selected}
              allPeople={people}
              relationships={relationships}
              treeDataRevision={treeDataRevision}
              onSaved={load}
              onError={setErr}
            />
          )}
        </aside>
      </div>
      </GraphQuickLinkProvider>

      {linkPairPeople && (
        <LinkTwoPeopleDialog
          treeId={treeId}
          open
          a={linkPairPeople.a}
          b={linkPairPeople.b}
          relationships={relationships}
          onClose={() => {
            setLinkPair(null)
            setErr(null)
          }}
          onDone={async () => {
            await load()
            setNotice('Ryšys išsaugotas.')
            setErr(null)
          }}
          onError={(msg) => setErr(msg)}
        />
      )}
    </div>
  )
}

function PersonEditor({
  treeId,
  person,
  allPeople,
  relationships,
  treeDataRevision,
  onSaved,
  onError,
}: {
  treeId: string
  person: Person
  allPeople: Person[]
  relationships: Relationship[]
  treeDataRevision: string
  onSaved: () => Promise<void>
  onError: (s: string | null) => void
}) {
  const [given, setGiven] = useState(person.given_name)
  const [family, setFamily] = useState(person.family_name)
  const [gender, setGender] = useState(person.gender)
  const [birth, setGimimas] = useState(toDateInput(person.birth_date))
  const [death, setMirtis] = useState(toDateInput(person.death_date))
  const [notes, setPastabos] = useState(person.notes)
  const [photo, setPhoto] = useState(person.photo_path)
  const [ctx, setCtx] = useState<api.PersonContext | null>(null)
  const [attachments, setAttachments] = useState<api.Attachment[]>([])
  const [attDesc, setAttDesc] = useState('')
  const attFileRef = useRef<HTMLInputElement>(null)
  const profilePhotoRef = useRef<HTMLInputElement>(null)

  const [events, setEvents] = useState<api.PersonEvent[]>([])
  const [evType, setEvType] = useState('BIRT')
  const [evDate, setEvDate] = useState('')
  const [evPlace, setEvPlace] = useState('')
  const [evNotes, setEvNotes] = useState('')
  const [editingEventId, setEditingEventId] = useState<string | null>(null)
  const [mirrorCoupleVital, setMirrorCoupleVital] = useState(true)

  const loadAttachments = useCallback(async () => {
    try {
      setAttachments(await api.listAttachments(treeId, person.id))
    } catch {
      setAttachments([])
    }
  }, [person.id])

  const loadEvents = useCallback(async () => {
    try {
      setEvents(await api.listPersonEvents(treeId, person.id))
    } catch {
      setEvents([])
    }
  }, [person.id])

  const refreshAfterChange = useCallback(async () => {
    await onSaved()
    try {
      setCtx(await api.fetchPersonContext(treeId, person.id))
    } catch {
      setCtx(null)
    }
    await loadAttachments()
    await loadEvents()
  }, [onSaved, person.id, loadAttachments, loadEvents])

  useEffect(() => {
    setGiven(person.given_name)
    setFamily(person.family_name)
    setGender(person.gender)
    setGimimas(toDateInput(person.birth_date))
    setMirtis(toDateInput(person.death_date))
    setPastabos(person.notes)
    setPhoto(person.photo_path)
    setEditingEventId(null)
    setEvType('BIRT')
    setEvDate('')
    setEvPlace('')
    setEvNotes('')
    setMirrorCoupleVital(true)
  }, [person])

  useEffect(() => {
    let cancelled = false
    void api
      .fetchPersonContext(treeId, person.id)
      .then((c) => {
        if (!cancelled) setCtx(c)
      })
      .catch(() => {
        if (!cancelled) setCtx(null)
      })
    return () => {
      cancelled = true
    }
  }, [treeId, person.id, treeDataRevision])

  useEffect(() => {
    void loadAttachments()
  }, [loadAttachments, treeDataRevision])

  useEffect(() => {
    void loadEvents()
  }, [loadEvents, treeDataRevision])

  useEffect(() => {
    if (editingEventId) return
    if (evType === 'BIRT') setEvDate(birth)
    if (evType === 'DEAT') setEvDate(death)
  }, [editingEventId, evType, birth, death])

  const others = allPeople.filter((p) => p.id !== person.id)

  const soleSpouse = useMemo(
    () => (ctx?.spouses?.length === 1 ? ctx.spouses[0] : undefined),
    [ctx?.spouses],
  )

  const showMirrorCoupleOption =
    !editingEventId && soleSpouse && (evType === 'MARR' || evType === 'DIV')

  const profilePreviewUrl = (() => {
    const p = (photo ?? '').trim()
    if (!p) return null
    if (p.startsWith('/api/') || p.startsWith('http://') || p.startsWith('https://')) return p
    return null
  })()
  const profileInitials = (() => {
    const g = given.trim()[0]
    const f = family.trim()[0]
    if (g || f) return `${g ?? ''}${f ?? ''}`.toUpperCase()
    return '?'
  })()

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
      <h2 style={{ margin: '0 0 8px', fontSize: 18 }}>Asmuo</h2>
      <label style={{ display: 'flex', flexDirection: 'column', gap: 4, fontSize: 13 }}>
        Vardas
        <input value={given} onChange={(e) => setGiven(e.target.value)} />
      </label>
      <label style={{ display: 'flex', flexDirection: 'column', gap: 4, fontSize: 13 }}>
        Pavardė
        <input value={family} onChange={(e) => setFamily(e.target.value)} />
      </label>
      <label style={{ display: 'flex', flexDirection: 'column', gap: 4, fontSize: 13 }}>
        Lytis
        <select value={gender} onChange={(e) => setGender(Number(e.target.value))}>
          <option value={0}>Nežinoma</option>
          <option value={1}>Vyras</option>
          <option value={2}>Moteris</option>
        </select>
      </label>
      <label style={{ display: 'flex', flexDirection: 'column', gap: 4, fontSize: 13 }}>
        Gimimas
        <input type="date" value={birth} onChange={(e) => setGimimas(e.target.value)} />
      </label>
      <label style={{ display: 'flex', flexDirection: 'column', gap: 4, fontSize: 13 }}>
        Mirtis
        <input type="date" value={death} onChange={(e) => setMirtis(e.target.value)} />
      </label>
      <label style={{ display: 'flex', flexDirection: 'column', gap: 4, fontSize: 13 }}>
        Pastabos
        <textarea rows={3} value={notes} onChange={(e) => setPastabos(e.target.value)} />
      </label>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
        <div style={{ fontSize: 13, fontWeight: 600 }}>Profilio nuotrauka</div>
        <div style={{ display: 'flex', gap: 12, alignItems: 'center', flexWrap: 'wrap' }}>
          <div
            style={{
              width: 72,
              height: 72,
              borderRadius: 8,
              overflow: 'hidden',
              flexShrink: 0,
              border: '1px solid #e2e8f0',
              background: '#f8fafc',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
            }}
          >
            {profilePreviewUrl ? (
              <img
                src={profilePreviewUrl}
                alt=""
                style={{ maxWidth: '100%', maxHeight: '100%', width: 'auto', height: 'auto', objectFit: 'contain' }}
              />
            ) : (
              <div
                style={{
                  width: '100%',
                  height: '100%',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  background: 'linear-gradient(145deg, #f1f5f9, #e2e8f0)',
                  fontSize: 20,
                  fontWeight: 700,
                  color: '#64748b',
                  letterSpacing: '0.05em',
                }}
              >
                {profileInitials}
              </div>
            )}
          </div>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 6, minWidth: 0 }}>
            <input
              ref={profilePhotoRef}
              type="file"
              accept="image/jpeg,image/png,image/gif,image/webp"
              style={{ display: 'none' }}
              onChange={async (e) => {
                const f = e.target.files?.[0]
                e.target.value = ''
                if (!f) return
                if (!f.type.startsWith('image/')) {
                  onError('Pasirinkite vaizdo failą (JPEG, PNG, GIF arba WebP).')
                  return
                }
                onError(null)
                try {
                  const att = await api.uploadAttachment(treeId, person.id, f, 'Profilio nuotrauka')
                  setPhoto(att.url)
                  await api.patchPerson(treeId, person.id, { photo_path: att.url })
                  await refreshAfterChange()
                } catch (err) {
                  onError(err instanceof Error ? err.message : String(err))
                }
              }}
            />
            <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', alignItems: 'center' }}>
              <button type="button" onClick={() => profilePhotoRef.current?.click()}>
                Įkelti nuotrauką
              </button>
              {(photo ?? '').trim() !== '' && (
                <button
                  type="button"
                  onClick={async () => {
                    onError(null)
                    try {
                      setPhoto('')
                      await api.patchPerson(treeId, person.id, { photo_path: '' })
                      await refreshAfterChange()
                    } catch (err) {
                      onError(err instanceof Error ? err.message : String(err))
                    }
                  }}
                >
                  Pašalinti nuotrauką
                </button>
              )}
            </div>
            <p style={{ margin: 0, fontSize: 11, color: '#64748b' }}>
              Saugoma kaip ir kiti priedai. Nuotrauką taip pat galite pasirinkti iš skilties „Failai ir nuotraukos“ žemiau.
            </p>
          </div>
        </div>
      </div>
      <button
        type="button"
        onClick={async () => {
          onError(null)
          try {
            const birthD = parseDateInputUtc(birth)
            const deathD = parseDateInputUtc(death)
            if (birthD && deathD && deathD.getTime() < birthD.getTime()) {
              onError('Mirties data negali būti ankstesnė už gimimo datą.')
              return
            }
            await api.patchPerson(treeId, person.id, {
              given_name: given,
              family_name: family,
              gender,
              birth_date: patchDateFromInput(birth),
              death_date: patchDateFromInput(death),
              notes,
              photo_path: photo,
            })
            await refreshAfterChange()
          } catch (e) {
            onError(e instanceof Error ? e.message : String(e))
          }
        }}
      >
        Išsaugoti
      </button>

      <div
        style={{
          border: '1px solid #e2e8f0',
          borderRadius: 6,
          padding: 10,
          display: 'flex',
          flexDirection: 'column',
          gap: 8,
        }}
      >
        <h3 style={{ margin: 0, fontSize: 14 }}>Failai ir nuotraukos</h3>
        <p style={{ margin: 0, fontSize: 11, color: '#64748b' }}>
          Dokumentai ir papildomos nuotraukos: JPEG, PNG, GIF, WebP, PDF, paprastas tekstas, Word. Daugiausia 32&nbsp;MB. Saugoma serveryje.
          Nuotraukoje naudokite „Nustatyti profilio nuotrauką“, kad ji būtų rodoma diagramoje.
        </p>
        <label style={{ display: 'flex', flexDirection: 'column', gap: 4, fontSize: 12 }}>
          Pastaba (nebūtina)
          <input
            value={attDesc}
            onChange={(e) => setAttDesc(e.target.value)}
            placeholder="pvz. gimimo liudijimas"
            style={{ padding: 6 }}
          />
        </label>
        <input
          ref={attFileRef}
          type="file"
          accept="image/jpeg,image/png,image/gif,image/webp,application/pdf,text/plain,.doc,.docx"
          style={{ display: 'none' }}
          onChange={async (e) => {
            const f = e.target.files?.[0]
            e.target.value = ''
            if (!f) return
            onError(null)
            try {
              await api.uploadAttachment(treeId, person.id, f, attDesc)
              setAttDesc('')
              await refreshAfterChange()
            } catch (err) {
              onError(err instanceof Error ? err.message : String(err))
            }
          }}
        />
        <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', alignItems: 'center' }}>
          <button type="button" onClick={() => attFileRef.current?.click()}>
            Įkelti failą
          </button>
        </div>
        {attachments.length > 0 && (
          <ul style={{ margin: 0, paddingLeft: 0, listStyle: 'none', fontSize: 12 }}>
            {attachments.map((a) => (
              <li
                key={a.id}
                style={{
                  display: 'flex',
                  gap: 8,
                  alignItems: 'flex-start',
                  padding: '6px 0',
                  borderTop: '1px solid #f1f5f9',
                }}
              >
                {a.mime_type.startsWith('image/') ? (
                  <div
                    style={{
                      width: 48,
                      height: 48,
                      borderRadius: 4,
                      border: '1px solid #e2e8f0',
                      background: '#f8fafc',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      flexShrink: 0,
                    }}
                  >
                    <img
                      src={a.url}
                      alt=""
                      style={{ maxWidth: '100%', maxHeight: '100%', objectFit: 'contain' }}
                    />
                  </div>
                ) : (
                  <div
                    style={{
                      width: 48,
                      height: 48,
                      borderRadius: 4,
                      background: '#f1f5f9',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      fontSize: 10,
                      color: '#64748b',
                    }}
                  >
                    doc
                  </div>
                )}
                <div style={{ flex: 1, minWidth: 0 }}>
                  <div style={{ fontWeight: 500, wordBreak: 'break-word' }}>{a.original_name}</div>
                  {a.description && <div style={{ color: '#64748b' }}>{a.description}</div>}
                  <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6, marginTop: 4 }}>
                    <a href={a.url} target="_blank" rel="noreferrer">
                      Atidaryti
                    </a>
                    {a.mime_type.startsWith('image/') && (
                      <button
                        type="button"
                        style={{ fontSize: 11, padding: '2px 6px' }}
                        onClick={async () => {
                          onError(null)
                          try {
                            setPhoto(a.url)
                            await api.patchPerson(treeId, person.id, { photo_path: a.url })
                            await refreshAfterChange()
                          } catch (err) {
                            onError(err instanceof Error ? err.message : String(err))
                          }
                        }}
                      >
                        Nustatyti profilio nuotrauką
                      </button>
                    )}
                    <button
                      type="button"
                      style={{ fontSize: 11, padding: '2px 6px' }}
                      onClick={async () => {
                        if (!confirm(`Pašalinti ${a.original_name}?`)) return
                        onError(null)
                        try {
                          await api.deleteAttachment(treeId, a.id)
                          await refreshAfterChange()
                        } catch (err) {
                          onError(err instanceof Error ? err.message : String(err))
                        }
                      }}
                    >
                      Ištrinti
                    </button>
                  </div>
                </div>
              </li>
            ))}
          </ul>
        )}
      </div>

      <div
        style={{
          border: '1px solid #e2e8f0',
          borderRadius: 6,
          padding: 10,
          display: 'flex',
          flexDirection: 'column',
          gap: 8,
        }}
      >
        <h3 style={{ margin: 0, fontSize: 14 }}>Gyvenimo įvykiai</h3>
        <p style={{ margin: 0, fontSize: 11, color: '#64748b' }}>
          Gimimas, mirtis, gyvenamoji vieta ir kt. Datoms naudojamas tas pats kalendorius kaip pagrindiniams Gimimo/Mirties laukams.
          Santuoką ir skyrybas galima nukopijuoti sutuoktiniui vienu žingsniu, jei yra vienas susietas sutuoktinis.
        </p>
        <label style={{ display: 'flex', flexDirection: 'column', gap: 4, fontSize: 12 }}>
          Tipas
          <select
            value={evType}
            onChange={(e) => {
              const next = e.target.value
              setEvType(next)
              if (next === 'BIRT') setEvDate(birth || '')
              else if (next === 'DEAT') setEvDate(death || '')
              else setEvDate('')
            }}
            style={{ padding: 6 }}
          >
            {EVENT_TYPE_OPTIONS.map((o) => (
              <option key={o.value} value={o.value}>
                {o.label} ({o.value})
              </option>
            ))}
          </select>
        </label>
        <label style={{ display: 'flex', flexDirection: 'column', gap: 4, fontSize: 12 }}>
          Data (nebūtina)
          <input
            type="date"
            value={evDate}
            onChange={(e) => setEvDate(e.target.value)}
            min={
              evType === 'BIRT'
                ? undefined
                : evType === 'BURI'
                  ? death || birth || undefined
                  : birth || undefined
            }
            max={evType === 'DEAT' || evType === 'BURI' ? undefined : death || undefined}
            style={{ padding: 6 }}
          />
        </label>
        <label style={{ display: 'flex', flexDirection: 'column', gap: 4, fontSize: 12 }}>
          Vieta (nebūtina)
          <input value={evPlace} onChange={(e) => setEvPlace(e.target.value)} style={{ padding: 6 }} />
        </label>
        <label style={{ display: 'flex', flexDirection: 'column', gap: 4, fontSize: 12 }}>
          Pastabos (nebūtina)
          <textarea rows={2} value={evNotes} onChange={(e) => setEvNotes(e.target.value)} style={{ padding: 6 }} />
        </label>
        {showMirrorCoupleOption && (
          <label
            style={{
              fontSize: 12,
              display: 'flex',
              alignItems: 'flex-start',
              gap: 8,
              cursor: 'pointer',
              color: '#334155',
            }}
          >
            <input
              type="checkbox"
              checked={mirrorCoupleVital}
              onChange={(e) => setMirrorCoupleVital(e.target.checked)}
              style={{ marginTop: 2 }}
            />
            <span>
              Taip pat pridėti tą pačią {evType === 'MARR' ? 'santuoką' : 'skyrybas'} asmeniui{' '}
              <strong>{displayName(soleSpouse!)}</strong> (ta pati data, vieta, pastabos)
            </span>
          </label>
        )}
        <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', alignItems: 'center' }}>
          <button
            type="button"
            onClick={async () => {
              onError(null)
              try {
                const evD = evDate.trim() ? parseDateInputUtc(evDate) : null
                if (evDate.trim() && !evD) {
                  onError('Įvykio data turi būti tinkama.')
                  return
                }
                const birthD = parseDateInputUtc(birth)
                const deathD = parseDateInputUtc(death)
                if (evD) {
                  if (birthD && evType !== 'BIRT' && evD.getTime() < birthD.getTime()) {
                    onError('Įvykio data turi būti gimimo dieną ar vėliau.')
                    return
                  }
                  if (deathD && evType !== 'DEAT' && evType !== 'BURI' && evD.getTime() > deathD.getTime()) {
                    onError('Įvykio data turi būti mirties dieną ar anksčiau.')
                    return
                  }
                  if (evType === 'DEAT' && birthD && evD.getTime() < birthD.getTime()) {
                    onError('Mirties įvykis negali būti ankstesnis už gimimo datą.')
                    return
                  }
                  if (evType === 'BIRT' && deathD && evD.getTime() > deathD.getTime()) {
                    onError('Gimimo įvykis negali būti vėlesnis už mirties datą.')
                    return
                  }
                  if (evType === 'BURI' && deathD && evD.getTime() < deathD.getTime()) {
                    onError('Laidojimo įvykis negali būti ankstesnis už mirties datą.')
                    return
                  }
                  if (evType === 'MARR' && birthD) {
                    const age = yearsOldOn(birthD, evD)
                    if (age < 18) {
                      onError('Santuoka galima nuo 18 metų.')
                      return
                    }
                  }
                }

                if (evD && (evType === 'BIRT' || evType === 'DEAT')) {
                  const candidateBirth = evType === 'BIRT' ? evD : birthD
                  const candidateDeath = evType === 'DEAT' ? evD : deathD
                  if (candidateBirth && candidateDeath && candidateDeath.getTime() < candidateBirth.getTime()) {
                    onError('Mirties data negali būti ankstesnė už gimimo datą.')
                    return
                  }
                  if (evType === 'BIRT') {
                    setGimimas(evDate.trim())
                    await api.patchPerson(treeId, person.id, { birth_date: patchDateFromInput(evDate) })
                  } else {
                    setMirtis(evDate.trim())
                    await api.patchPerson(treeId, person.id, { death_date: patchDateFromInput(evDate) })
                  }
                }
                if (editingEventId) {
                  await api.patchEvent(treeId, editingEventId, {
                    event_type: evType,
                    date_text: evDate.trim(),
                    place: evPlace,
                    notes: evNotes,
                  })
                } else {
                  const payload = {
                    event_type: evType,
                    date_text: evDate.trim() || undefined,
                    place: evPlace.trim() || undefined,
                    notes: evNotes.trim() || undefined,
                  }
                  await api.createPersonEvent(treeId, person.id, payload)
                  if (
                    mirrorCoupleVital &&
                    soleSpouse &&
                    (evType === 'MARR' || evType === 'DIV')
                  ) {
                    await api.createPersonEvent(treeId, soleSpouse.id, {
                      event_type: evType,
                      date_text: payload.date_text,
                      place: payload.place,
                      notes: payload.notes,
                    })
                  }
                }
                setEditingEventId(null)
                setEvType('BIRT')
                setEvDate('')
                setEvPlace('')
                setEvNotes('')
                await refreshAfterChange()
              } catch (e) {
                onError(e instanceof Error ? e.message : String(e))
              }
            }}
          >
            {editingEventId ? 'Atnaujinti įvykį' : 'Pridėti įvykį'}
          </button>
          {editingEventId && (
            <button
              type="button"
              onClick={() => {
                setEditingEventId(null)
                setEvType('BIRT')
                setEvDate('')
                setEvPlace('')
                setEvNotes('')
              }}
            >
              Atšaukti redagavimą
            </button>
          )}
        </div>
        {events.length > 0 && (
          <ul style={{ margin: 0, paddingLeft: 0, listStyle: 'none', fontSize: 12 }}>
            {events.map((ev) => (
              <li
                key={ev.id}
                style={{
                  borderTop: '1px solid #e2e8f0',
                  paddingTop: 8,
                  marginTop: 8,
                }}
              >
                <div style={{ fontWeight: 600 }}>
                  {eventTypeLabel(ev.event_type)}
                  {ev.date_text ? ` · ${ev.date_text}` : ''}
                </div>
                {ev.place && <div style={{ color: '#64748b' }}>{ev.place}</div>}
                {ev.notes && <div>{ev.notes}</div>}
                <div style={{ display: 'flex', gap: 8, marginTop: 4 }}>
                  <button
                    type="button"
                    style={{ fontSize: 11, padding: '2px 6px' }}
                    onClick={() => {
                      setEditingEventId(ev.id)
                      setEvType(ev.event_type)
                      setEvDate(/^\d{4}-\d{2}-\d{2}$/.test(ev.date_text) ? ev.date_text : '')
                      setEvPlace(ev.place)
                      setEvNotes(ev.notes)
                    }}
                  >
                    Redaguoti
                  </button>
                  <button
                    type="button"
                    style={{ fontSize: 11, padding: '2px 6px' }}
                    onClick={async () => {
                      if (!confirm('Ištrinti šį įvykį?')) return
                      onError(null)
                      try {
                        await api.deleteEvent(treeId, ev.id)
                        await refreshAfterChange()
                      } catch (e) {
                        onError(e instanceof Error ? e.message : String(e))
                      }
                    }}
                  >
                    Ištrinti
                  </button>
                </div>
              </li>
            ))}
          </ul>
        )}
      </div>

      <hr style={{ border: 0, borderTop: '1px solid #e2e8f0' }} />

      <h3 style={{ margin: '0 0 6px', fontSize: 14 }}>Tėvai (motina / tėvas)</h3>
      <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', alignItems: 'center' }}>
        <PersonSelect
          label="Motina"
          value={ctx?.mother?.id ?? ''}
          options={others}
          onPick={async (id) => {
            onError(null)
            try {
              if (id) {
                const msg = validateParentChildLink(id, person.id, relationships)
                if (msg) throw new Error(msg)
              }
              if (ctx?.mother && ctx.mother.id !== id) {
                await api.links.unlinkMother(treeId, ctx.mother.id, person.id)
              }
              if (id) await api.links.motherChild(treeId, id, person.id)
              await refreshAfterChange()
            } catch (e) {
              onError(e instanceof Error ? e.message : String(e))
            }
          }}
        />
        <PersonSelect
          label="Tėvas"
          value={ctx?.father?.id ?? ''}
          options={others}
          onPick={async (id) => {
            onError(null)
            try {
              if (id) {
                const msg = validateParentChildLink(id, person.id, relationships)
                if (msg) throw new Error(msg)
              }
              if (ctx?.father && ctx.father.id !== id) {
                await api.links.unlinkFather(treeId, ctx.father.id, person.id)
              }
              if (id) await api.links.fatherChild(treeId, id, person.id)
              await refreshAfterChange()
            } catch (e) {
              onError(e instanceof Error ? e.message : String(e))
            }
          }}
        />
      </div>

      <LinkSection
        title="Pridėti vaiką"
        onLink={async (oid) => {
          const msg = validateParentChildLink(person.id, oid, relationships)
          if (msg) throw new Error(msg)

          if (gender === 2) {
            await api.links.motherChild(treeId, person.id, oid)
          } else if (gender === 1) {
            await api.links.fatherChild(treeId, person.id, oid)
          } else {
            throw new Error('Nustatykite lytį, kad pridėtumėte vaiką kaip motiną/tėvą.')
          }
          await refreshAfterChange()
        }}
        others={others}
        onError={onError}
      />
      <LinkSection
        title="Pridėti sutuoktinį"
        onLink={async (oid) => {
          const msg = validateSpouseLink(person.id, oid, relationships)
          if (msg) throw new Error(msg)
          await api.links.spouse(treeId, person.id, oid)
          await refreshAfterChange()
        }}
        others={others}
        onError={onError}
      />
      <LinkSection
        title="Pridėti brolį/seserį"
        onLink={async (oid) => {
          const msg = validateSiblingLink(person.id, oid, relationships)
          if (msg) throw new Error(msg)
          await api.links.sibling(treeId, person.id, oid)
          await refreshAfterChange()
        }}
        others={others}
        onError={onError}
      />

      {ctx && (
        <>
          <h3 style={{ margin: '12px 0 6px', fontSize: 14 }}>Ryšiai</h3>
          <RelList
            title="Tėvai"
            people={ctx.parents}
            onRemove={(p) => api.unlinkAnyParentChild(treeId, p.id, person.id)}
            onError={onError}
            onSaved={refreshAfterChange}
          />
          <RelList
            title="Vaikai"
            people={ctx.children}
            onRemove={(p) => api.unlinkAnyParentChild(treeId, person.id, p.id)}
            onError={onError}
            onSaved={refreshAfterChange}
          />
          <RelList
            title="Sutuoktiniai"
            people={ctx.spouses}
            onRemove={(p) => api.links.unlinkSpouse(treeId, person.id, p.id)}
            onError={onError}
            onSaved={refreshAfterChange}
          />
          <RelList
            title="Broliai ir seserys"
            people={ctx.siblings}
            onRemove={(p) => api.links.unlinkSibling(treeId, person.id, p.id)}
            onError={onError}
            onSaved={refreshAfterChange}
          />
        </>
      )}
    </div>
  )
}

function PersonSelect({
  label,
  value,
  options,
  onPick,
}: {
  label: string
  value: string
  options: Person[]
  onPick: (id: string) => void | Promise<void>
}) {
  return (
    <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
      {label}
      <select
        value={value}
        onChange={(e) => void onPick(e.target.value)}
        style={{ minWidth: 140 }}
      >
        <option value="">-</option>
        {options.map((p) => (
          <option key={p.id} value={p.id}>
            {displayName(p)}
          </option>
        ))}
      </select>
    </label>
  )
}

function LinkSection({
  title,
  others,
  onLink,
  onError,
}: {
  title: string
  others: Person[]
  onLink: (otherId: string) => Promise<void>
  onError: (s: string | null) => void
}) {
  const [oid, setOid] = useState('')
  return (
    <div style={{ display: 'flex', gap: 8, alignItems: 'flex-end', flexWrap: 'wrap' }}>
      <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
        {title}
        <select value={oid} onChange={(e) => setOid(e.target.value)} style={{ minWidth: 160 }}>
          <option value="">Pasirinkite…</option>
          {others.map((p) => (
            <option key={p.id} value={p.id}>
              {displayName(p)}
            </option>
          ))}
        </select>
      </label>
      <button
        type="button"
        disabled={!oid}
        onClick={async () => {
          if (!oid) return
          onError(null)
          try {
            await onLink(oid)
            setOid('')
          } catch (e) {
            onError(e instanceof Error ? e.message : String(e))
          }
        }}
      >
        Susieti
      </button>
    </div>
  )
}

function RelList({
  title,
  people,
  onRemove,
  onError,
  onSaved,
}: {
  title: string
  people: Person[]
  onRemove: (p: Person) => Promise<void>
  onError: (s: string | null) => void
  onSaved: () => Promise<void>
}) {
  if (people.length === 0) return null
  return (
    <div style={{ marginBottom: 8 }}>
      <div style={{ fontSize: 12, fontWeight: 600, marginBottom: 4 }}>{title}</div>
      <ul style={{ margin: 0, paddingLeft: 16, fontSize: 13 }}>
        {people.map((p) => (
          <li key={p.id} style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            {displayName(p)}
            <button
              type="button"
              style={{ fontSize: 11, padding: '2px 6px' }}
              onClick={async () => {
                onError(null)
                try {
                  await onRemove(p)
                  await onSaved()
                } catch (e) {
                  onError(e instanceof Error ? e.message : String(e))
                }
              }}
            >
              Pašalinti
            </button>
          </li>
        ))}
      </ul>
    </div>
  )
}
