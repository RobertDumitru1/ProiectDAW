import { createContext, useCallback, useContext, useEffect, useState } from 'react'

const ToastContext = createContext(null)

// const toast = useToast();  toast('Postare publicată')
export const useToast = () => useContext(ToastContext)

export function ToastProvider({ children }) {
  const [toast, setToast] = useState(null)
  const show = useCallback((message) => setToast({ message }), [])

  useEffect(() => {
    if (!toast) return
    const timer = setTimeout(() => setToast(null), 3500)
    return () => clearTimeout(timer)
  }, [toast])

  return (
    <ToastContext value={show}>
      {children}
      <div className="toast-area" role="status">
        {toast && <p className="toast">{toast.message}</p>}
      </div>
    </ToastContext>
  )
}
