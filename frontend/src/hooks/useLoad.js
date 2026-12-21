import { useCallback, useEffect, useState } from 'react'

// Încarcă date și ține minte cele trei stări: se încarcă, eroare, date.
//   const user = useLoad(() => getUser(id), [id])
//   user.data, user.error, user.reload(), user.setData(noileDate)
// `deps` funcționează ca la useEffect: când se schimbă, datele se cer din nou.
export function useLoad(load, deps) {
  const key = JSON.stringify(deps)
  const [state, setState] = useState({ key: null, data: null, error: null })
  const [version, setVersion] = useState(0)

  useEffect(() => {
    // Dacă utilizatorul trece la altă pagină înainte de răspuns, răspunsul vechi se ignoră.
    let active = true
    load().then(
      (data) => active && setState({ key, data, error: null }),
      (error) => active && setState({ key, data: null, error }),
    )
    return () => {
      active = false
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key, version])

  const reload = useCallback(() => setVersion((v) => v + 1), [])
  const setData = useCallback(
    (change) => setState((s) => ({
      ...s,
      data: typeof change === 'function' ? change(s.data) : change,
    })),
    [],
  )

  const current = state.key === key // datele aparțin parametrilor actuali
  return {
    data: current ? state.data : null,
    error: current ? state.error : null,
    reload,
    setData,
  }
}
