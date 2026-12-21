import { Lock } from 'lucide-react'
import { Link } from 'react-router-dom'
import Avatar from './Avatar'

// Un student într-o listă. `children` sunt butoanele din dreapta (acceptă, elimină...).
export default function UserRow({ user, children }) {
  return (
    <li className="row">
      <div className="margin"><Avatar user={user} /></div>
      <div className="row-body row-split">
        <div>
          <h3>
            <Link to={`/studenti/${user.id}`}>{user.full_name || user.email}</Link>
            {user.visibility === 'private' && (
              <span className="private"><Lock size={14} aria-hidden="true" /> profil privat</span>
            )}
          </h3>
          {user.bio && <p className="muted">{user.bio}</p>}
          {user.faculty && <p className="muted">{user.faculty}, anul {user.study_year}</p>}
        </div>
        {children && <div className="actions">{children}</div>}
      </div>
    </li>
  )
}
