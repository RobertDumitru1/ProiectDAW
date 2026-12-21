import { useRef } from 'react'
import { useAction } from '../hooks/useAction'

// Buton pentru acțiuni care nu pot fi anulate: cere confirmare într-un dialog.
export default function ConfirmButton({ label, title, message, onConfirm, icon: Icon, small }) {
  const dialog = useRef(null)
  const [run, busy] = useAction()

  const confirm = () => run(async () => {
    try {
      await onConfirm()
    } finally {
      dialog.current?.close()
    }
  })

  return (
    <>
      <button
        type="button"
        className={small ? 'link-button danger' : 'button danger'}
        onClick={() => dialog.current.showModal()}
      >
        {Icon && <Icon size={17} aria-hidden="true" />}
        {label}
      </button>
      <dialog ref={dialog} className="dialog" aria-label={title}>
        <h2>{title}</h2>
        <p>{message}</p>
        <div className="actions">
          <button type="button" className="button button-danger" onClick={confirm} disabled={busy}>
            {label}
          </button>
          <button type="button" className="button" onClick={() => dialog.current.close()}>
            Renunță
          </button>
        </div>
      </dialog>
    </>
  )
}
