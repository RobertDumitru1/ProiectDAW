import { useState } from 'react'
import { useToast } from '../context/ToastContext'

// Pentru butoane care trimit o cerere: blochează dublul clic și arată erorile.
//   const [run, busy] = useAction()
//   <button disabled={busy} onClick={() => run(async () => { ... })}>
export function useAction() {
  const [busy, setBusy] = useState(false)
  const toast = useToast()

  async function run(action) {
    if (busy) return
    setBusy(true)
    try {
      await action()
    } catch (error) {
      toast(error.message)
    } finally {
      setBusy(false)
    }
  }

  return [run, busy]
}
