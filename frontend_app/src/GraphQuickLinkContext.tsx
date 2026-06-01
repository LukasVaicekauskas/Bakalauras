import { createContext, useContext, type ReactNode } from 'react'

export type GraphQuickLinkContextValue = {
  pendingFromId: string | null
  startLinkFrom: (personId: string) => void
  cancelPending: () => void
}

const GraphQuickLinkContext = createContext<GraphQuickLinkContextValue | null>(null)

export function GraphQuickLinkProvider({
  value,
  children,
}: {
  value: GraphQuickLinkContextValue
  children: ReactNode
}) {
  return <GraphQuickLinkContext.Provider value={value}>{children}</GraphQuickLinkContext.Provider>
}

export function useGraphQuickLink(): GraphQuickLinkContextValue {
  const v = useContext(GraphQuickLinkContext)
  if (!v) {
    throw new Error('useGraphQuickLink must be used within GraphQuickLinkProvider')
  }
  return v
}
