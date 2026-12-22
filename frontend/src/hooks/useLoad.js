import { useCallback, useEffect, useState } from 'react'

export function useLoad(load, deps) {
  const key = JSON.stringify(deps)
  const [state, setState] = useState({ key: null, data: null, error: null })
  const [version, setVersion] = useState(0)

  useEffect(() => {
    let active = true
    load().then(
      (data) => active && setState({ key, data, error: null }),
      (error) => active && setState({ key, data: null, error }),
    )
    return () => {
      active = false
    }
  }, [key, version])

  const reload = useCallback(() => setVersion((v) => v + 1), [])
  const setData = useCallback(
    (change) => setState((s) => ({
      ...s,
      data: typeof change === 'function' ? change(s.data) : change,
    })),
    [],
  )

  const current = state.key === key
  return {
    data: current ? state.data : null,
    error: current ? state.error : null,
    reload,
    setData,
  }
}
