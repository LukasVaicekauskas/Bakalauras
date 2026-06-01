import { useEffect } from 'react'
import { useReactFlow } from '@xyflow/react'

export function FitViewOnChange({ tick }: { tick: string }) {
  const { fitView } = useReactFlow()
  useEffect(() => {
    const id1 = requestAnimationFrame(() => {
      fitView({ padding: 0.22, minZoom: 0.04, maxZoom: 1.2, duration: 240 })
    })
    const id2 = window.setTimeout(() => {
      fitView({ padding: 0.2, minZoom: 0.04, maxZoom: 1.2, duration: 180 })
    }, 60)
    return () => {
      cancelAnimationFrame(id1)
      window.clearTimeout(id2)
    }
  }, [tick, fitView])
  return null
}
