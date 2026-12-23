import { useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { getPosts, getSubjects } from '../api/posts'
import { usePage } from '../components/Pagination'
import PostList from '../components/PostList'
import Sheet from '../components/Sheet'
import { useAuth } from '../context/AuthContext'
import { useLoad } from '../hooks/useLoad'
import { count, KINDS } from '../lib/format'

export const POST_SORTS = [
  { value: 'newest', label: 'Cele mai noi' },
  { value: 'popular', label: 'Cele mai apreciate' },
  { value: 'updated', label: 'Actualizate recent' },
  { value: 'oldest', label: 'Cele mai vechi' },
  { value: 'title', label: 'Alfabetic (A–Z)' },
]

export default function PostsPage() {
  const { me } = useAuth()
  const [params, setParams] = useSearchParams()
  const page = usePage()

  const q = params.get('q') ?? ''
  const kind = params.get('kind') ?? ''
  const subject = params.get('subject') ?? ''
  const sort = params.get('sort') ?? 'newest'

  const [titleInput, setTitleInput] = useState(q)
  const subjectsState = useLoad(() => getSubjects(50), [])

  useEffect(() => {
    setTitleInput(q)
  }, [q])

  function updateParams(patch) {
    const merged = {
      q,
      kind,
      subject,
      sort,
      ...patch,
    }
    const next = {}
    if (merged.q.trim()) next.q = merged.q.trim()
    if (merged.kind) next.kind = merged.kind
    if (merged.subject) next.subject = merged.subject
    if (merged.sort && merged.sort !== 'newest') next.sort = merged.sort
    setParams(next)
  }

  function handleSubmit(event) {
    event.preventDefault()
    updateParams({ q: titleInput })
  }

  function handleReset() {
    setTitleInput('')
    setParams({})
  }

  const posts = useLoad(
    () => getPosts({ q, kind, subject, sort, page }),
    [q, kind, subject, sort, page, me?.id],
  )

  const knownSubjects = subjectsState.data?.items ?? []
  const hasCurrentSubject = !subject || knownSubjects.some((item) => item.subject === subject)
  const hasFilters = Boolean(q || kind || subject || sort !== 'newest')

  return (
    <Sheet
      title="Materiale de studiu"
      intro="Rezumate, exerciții rezolvate și explicații publicate pe profilurile publice."
      action={me?.profile_complete && <Link className="button button-main" to="/postari/noua">Publică un material</Link>}
    >
      <form className="section search-filters" role="search" onSubmit={handleSubmit}>
        <div className="filters-grid">
          <div className="field">
            <label htmlFor="posts-q">Caută în titlu</label>
            <input
              id="posts-q"
              type="search"
              placeholder="de exemplu deadlock sau integrare"
              value={titleInput}
              onChange={(e) => setTitleInput(e.target.value)}
            />
          </div>

          <div className="field">
            <label htmlFor="posts-kind">Tip material</label>
            <select
              id="posts-kind"
              value={kind}
              onChange={(e) => updateParams({ kind: e.target.value })}
            >
              <option value="">Toate tipurile</option>
              {Object.entries(KINDS).map(([k, label]) => (
                <option key={k} value={k}>{label}</option>
              ))}
            </select>
          </div>

          <div className="field">
            <label htmlFor="posts-subject">Materie</label>
            <select
              id="posts-subject"
              value={subject}
              onChange={(e) => updateParams({ subject: e.target.value })}
            >
              <option value="">Toate materiile</option>
              {!hasCurrentSubject && <option value={subject}>{subject}</option>}
              {knownSubjects.map((item) => (
                <option key={item.subject} value={item.subject}>
                  {item.subject} ({item.posts_count})
                </option>
              ))}
            </select>
          </div>

          <div className="field">
            <label htmlFor="posts-sort">Sortare</label>
            <select
              id="posts-sort"
              value={sort}
              onChange={(e) => updateParams({ sort: e.target.value })}
            >
              {POST_SORTS.map((opt) => (
                <option key={opt.value} value={opt.value}>{opt.label}</option>
              ))}
            </select>
          </div>
        </div>

        <div className="actions">
          <button className="button button-main">Aplică</button>
          {hasFilters && (
            <button type="button" className="button" onClick={handleReset}>Șterge filtrele</button>
          )}
        </div>
      </form>

      {posts.data && (
        <p className="section muted">{count(posts.data.total, 'material găsit', 'materiale găsite')}</p>
      )}

      <PostList
        state={posts}
        empty={<p>Nu există încă materiale publice pentru filtrele alese.</p>}
      />
    </Sheet>
  )
}
