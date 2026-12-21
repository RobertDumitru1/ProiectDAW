import { Lock } from 'lucide-react'
import { Link, useParams } from 'react-router-dom'
import { getUser, getUserPosts } from '../api/users'
import AsyncView from '../components/AsyncView'
import Avatar from '../components/Avatar'
import FollowButton from '../components/FollowButton'
import { usePage } from '../components/Pagination'
import PostList from '../components/PostList'
import { useAuth } from '../context/AuthContext'
import { useLoad } from '../hooks/useLoad'
import { useTitle } from '../hooks/useTitle'
import { count } from '../lib/format'

export default function ProfilePage() {
  const { id } = useParams()
  const { me } = useAuth()
  const state = useLoad(() => getUser(id), [id, me?.id])
  useTitle(state.data?.full_name)

  return (
    <article className="sheet">
      <AsyncView state={state}>
        {(user) => (
          <>
            <ProfileHead user={user} onChange={state.reload} />
            {/* user.full este decis de server, după regula de vizibilitate. */}
            {user.full ? <Activity user={user} /> : <PrivateNotice user={user} />}
          </>
        )}
      </AsyncView>
    </article>
  )
}

function ProfileHead({ user, onChange }) {
  return (
    <header className="profile-head">
      <Avatar user={user} size={112} />
      <div>
        <h1>{user.full_name}</h1>
        <p className="intro">{user.bio}</p>
        {user.full && (
          <p className="facts">
            {user.faculty && <span>{user.faculty}, anul {user.study_year}</span>}
            <span>{count(user.followers_count, 'urmăritor', 'urmăritori')}</span>
            <span>urmărește {count(user.following_count, 'student', 'studenți')}</span>
            {user.visibility === 'private' && (
              <span className="private"><Lock size={14} aria-hidden="true" /> profil privat</span>
            )}
          </p>
        )}
        <FollowButton user={user} onChange={onChange} />
      </div>
    </header>
  )
}

function PrivateNotice({ user }) {
  return (
    <div className="notice">
      <p className="private"><Lock size={18} aria-hidden="true" /> <strong>Profilul este privat</strong></p>
      <p>
        {user.relation === 'pending'
          ? 'Cererea ta așteaptă răspuns. După acceptare vei vedea aici facultatea, grupurile și postările.'
          : 'Facultatea, grupurile și postările sunt vizibile doar urmăritorilor acceptați.'}
      </p>
    </div>
  )
}

function Activity({ user }) {
  const page = usePage()
  const posts = useLoad(() => getUserPosts(user.id, page), [user.id, page])
  const isMine = user.relation === 'self'

  return (
    <>
      <section className="section">
        <h2>Grupuri de studiu</h2>
        {user.groups.length === 0 && <p className="muted">Nu face parte din niciun grup.</p>}
        <ul className="group-links">
          {user.groups.map((g) => (
            <li key={g.id}>
              <Link to={`/grupuri/${g.id}`}>{g.name}</Link> <span className="muted">{g.subject}</span>
            </li>
          ))}
        </ul>
      </section>
      <section>
        <div className="section section-split">
          <h2>Materiale publicate</h2>
          {isMine && <Link className="button button-main" to="/postari/noua">Publică un material</Link>}
        </div>
        <PostList
          state={posts}
          empty={<p>{isMine ? 'Nu ai publicat încă nimic. Începe cu un rezumat scurt.' : 'Nu a publicat încă nimic.'}</p>}
        />
      </section>
    </>
  )
}
