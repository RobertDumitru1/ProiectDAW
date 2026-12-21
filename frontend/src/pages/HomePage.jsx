import { useState } from 'react'
import { Link, Navigate, useNavigate } from 'react-router-dom'
import { getFeed } from '../api/posts'
import { usePage } from '../components/Pagination'
import PostList from '../components/PostList'
import Sheet from '../components/Sheet'
import { useAuth } from '../context/AuthContext'
import { useLoad } from '../hooks/useLoad'
import { useTitle } from '../hooks/useTitle'

// Aceeași adresă, "/", arată altceva în funcție de cine o deschide.
export default function HomePage() {
  const { me } = useAuth()
  if (!me) return <Welcome />
  if (me.profile_complete) return <Feed />
  return <Navigate to={me.role === 'admin' ? '/administrare' : '/profil/editare'} replace />
}

function Feed() {
  const page = usePage()
  const feed = useLoad(() => getFeed(page), [page])

  return (
    <Sheet
      title="Flux"
      intro="Materialele publicate de studenții pe care îi urmărești, cele mai noi primele."
      action={<Link className="button button-main" to="/postari/noua">Publică un material</Link>}
    >
      <PostList
        state={feed}
        empty={
          <>
            <p>Fluxul este gol. Urmărește câțiva colegi și vei vedea aici ce publică.</p>
            <Link className="button button-main" to="/cautare">Caută colegi</Link>
          </>
        }
      />
    </Sheet>
  )
}

function Welcome() {
  const [name, setName] = useState('')
  const navigate = useNavigate()
  useTitle('')

  function handleSubmit(event) {
    event.preventDefault()
    if (name.trim()) navigate('/cautare?q=' + encodeURIComponent(name.trim()))
  }

  return (
    <section className="cover">
      {/* Eticheta de pe coperta unui caiet: câmpul „Numele” este chiar căutarea. */}
      <div className="cover-label">
        <h1>Învață pentru examene cu materialele colegilor tăi</h1>
        <form className="cover-form" onSubmit={handleSubmit} role="search">
          <label htmlFor="cover-name">Numele</label>
          <input
            id="cover-name"
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="de exemplu Ana sau Popescu"
            autoComplete="off"
          />
          <button className="button button-main">Caută studentul</button>
        </form>
        <p>
          Căutarea merge și fără cont. Cu un cont publici rezumate și exerciții rezolvate,
          urmărești colegi și intri în grupuri de studiu.
        </p>
        <Link to="/inregistrare">Creează un cont</Link>
      </div>
    </section>
  )
}
