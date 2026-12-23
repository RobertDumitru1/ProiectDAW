import { useState } from 'react'
import { Link, Navigate, useNavigate, useSearchParams } from 'react-router-dom'
import { getFeed, getPosts, getSubjects } from '../api/posts'
import AsyncView from '../components/AsyncView'
import { usePage } from '../components/Pagination'
import PostCard from '../components/PostCard'
import PostList from '../components/PostList'
import Sheet from '../components/Sheet'
import { useAuth } from '../context/AuthContext'
import { useLoad } from '../hooks/useLoad'
import { useTitle } from '../hooks/useTitle'
import { count, KINDS } from '../lib/format'
import { POST_SORTS } from './PostsPage'

export default function HomePage() {
  const { me } = useAuth()
  if (!me) return <Welcome />
  if (me.profile_complete) return <Feed />
  return <Navigate to={me.role === 'admin' ? '/administrare' : '/profil/editare'} replace />
}

function Feed() {
  const [params, setParams] = useSearchParams()
  const page = usePage()
  const kind = params.get('kind') ?? ''
  const sort = params.get('sort') ?? 'newest'

  function updateFilter(patch) {
    const merged = { kind, sort, ...patch }
    const next = {}
    if (merged.kind) next.kind = merged.kind
    if (merged.sort && merged.sort !== 'newest') next.sort = merged.sort
    setParams(next)
  }

  const feed = useLoad(() => getFeed({ kind, sort, page }), [kind, sort, page])

  return (
    <Sheet
      title="Flux"
      intro="Materialele publicate de studenții pe care îi urmărești."
      action={<Link className="button button-main" to="/postari/noua">Publică un material</Link>}
    >
      <div className="section filters-grid">
        <div className="field">
          <label htmlFor="feed-kind">Tip material</label>
          <select
            id="feed-kind"
            value={kind}
            onChange={(e) => updateFilter({ kind: e.target.value })}
          >
            <option value="">Toate tipurile</option>
            {Object.entries(KINDS).map(([k, label]) => (
              <option key={k} value={k}>{label}</option>
            ))}
          </select>
        </div>

        <div className="field">
          <label htmlFor="feed-sort">Sortare</label>
          <select
            id="feed-sort"
            value={sort}
            onChange={(e) => updateFilter({ sort: e.target.value })}
          >
            {POST_SORTS.map((opt) => (
              <option key={opt.value} value={opt.value}>{opt.label}</option>
            ))}
          </select>
        </div>
      </div>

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

  const subjects = useLoad(() => getSubjects(8), [])
  const popular = useLoad(() => getPosts({ sort: 'popular', limit: 3 }), [])
  const recent = useLoad(() => getPosts({ sort: 'newest', limit: 3 }), [])

  function handleSubmit(event) {
    event.preventDefault()
    if (name.trim()) navigate('/cautare?q=' + encodeURIComponent(name.trim()))
  }

  return (
    <div>
      <section className="cover cover-hero">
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
            Căutarea și materialele publice merg și fără cont. Cu un cont publici rezumate și exerciții rezolvate,
            urmărești colegi și intri în grupuri de studiu.
          </p>
          <div className="actions">
            <Link className="button button-main" to="/materiale">Explorează materialele</Link>
            <Link className="button" to="/inregistrare">Creează un cont</Link>
          </div>
        </div>
      </section>

      <div className="landing-content">
        <div className="sheet">
          <section className="section">
            <div className="section-split">
              <h2>Materii principale</h2>
              <Link to="/materiale">Toate materialele</Link>
            </div>
            <AsyncView state={subjects} empty={<p className="muted">Nu există încă materii publicate.</p>}>
              {(data) => (
                <ul className="subject-chips">
                  {data.items.map((item) => (
                    <li key={item.subject}>
                      <Link className="subject-chip" to={`/materiale?subject=${encodeURIComponent(item.subject)}`}>
                        <strong>{item.subject}</strong>
                        <span className="muted">{count(item.posts_count, 'material', 'materiale')}</span>
                      </Link>
                    </li>
                  ))}
                </ul>
              )}
            </AsyncView>
          </section>

          <LandingPostSection
            title="Materiale populare"
            moreLink="/materiale?sort=popular"
            moreLabel="Vezi după popularitate"
            state={popular}
          />

          <LandingPostSection
            title="Materiale recente"
            moreLink="/materiale"
            moreLabel="Vezi cele mai noi"
            state={recent}
          />
        </div>
      </div>
    </div>
  )
}

function LandingPostSection({ title, moreLink, moreLabel, state }) {
  const replace = (changed) => state.setData((data) => ({
    ...data,
    items: data.items.map((p) => (p.id === changed.id ? changed : p)),
  }))

  return (
    <section>
      <div className="section section-split">
        <h2>{title}</h2>
        <Link to={moreLink}>{moreLabel}</Link>
      </div>
      <AsyncView state={state} empty={<p className="section muted">Nu există încă materiale publice.</p>}>
        {(data) => (
          <>
            {data.items.map((post) => (
              <PostCard key={post.id} post={post} onChange={replace} onDelete={state.reload} />
            ))}
          </>
        )}
      </AsyncView>
    </section>
  )
}
