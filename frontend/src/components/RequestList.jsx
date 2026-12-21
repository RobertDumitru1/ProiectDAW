import { useAction } from '../hooks/useAction'
import UserRow from './UserRow'

// Cereri în așteptare, cu Acceptă și Respinge. Folosită la urmărire și la grupuri.
export default function RequestList({ users, onAccept, onReject }) {
  const [run, busy] = useAction()
  return (
    <ul className="list">
      {users.map((user) => (
        <UserRow key={user.id} user={user}>
          <button className="button button-main" disabled={busy} onClick={() => run(() => onAccept(user))}>
            Acceptă
          </button>
          <button className="button" disabled={busy} onClick={() => run(() => onReject(user))}>
            Respinge
          </button>
        </UserRow>
      ))}
    </ul>
  )
}
