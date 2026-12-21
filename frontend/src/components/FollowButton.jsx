import { Link } from 'react-router-dom'
import { follow, unfollow } from '../api/users'
import { useAuth } from '../context/AuthContext'
import { useToast } from '../context/ToastContext'
import { useAction } from '../hooks/useAction'

// user.relation: none | pending | accepted | self
export default function FollowButton({ user, onChange }) {
  const { me } = useAuth()
  const toast = useToast()
  const [run, busy] = useAction()

  if (user.relation === 'self') {
    return <Link className="button" to="/profil/editare">Modifică profilul</Link>
  }
  if (!me) {
    return (
      <Link className="button button-main" to="/autentificare" state={{ from: `/studenti/${user.id}` }}>
        Intră în cont ca să urmărești
      </Link>
    )
  }
  if (!me.profile_complete) return null

  const start = () => run(async () => {
    const { status } = await follow(user.id)
    toast(status === 'pending' ? 'Cerere trimisă' : `Urmărești profilul ${user.full_name}`)
    onChange()
  })
  const stop = () => run(async () => {
    await unfollow(user.id)
    toast(user.relation === 'pending' ? 'Cerere anulată' : `Nu mai urmărești profilul ${user.full_name}`)
    onChange()
  })

  if (user.relation === 'none') {
    return (
      <button className="button button-main" onClick={start} disabled={busy}>
        {user.visibility === 'private' ? 'Trimite cerere de urmărire' : 'Urmărește'}
      </button>
    )
  }
  return (
    <button className="button" onClick={stop} disabled={busy}>
      {user.relation === 'pending' ? 'Anulează cererea' : 'Nu mai urmări'}
    </button>
  )
}
