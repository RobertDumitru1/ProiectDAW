import { useSearchParams } from 'react-router-dom'
import { searchUsers } from '../api/users'
import AsyncView from '../components/AsyncView'
import Pagination, { usePage } from '../components/Pagination'
import SearchForm from '../components/SearchForm'
import Sheet from '../components/Sheet'
import UserRow from '../components/UserRow'
import { useAuth } from '../context/AuthContext'
import { useLoad } from '../hooks/useLoad'
import { count } from '../lib/format'

export default function SearchPage() {
  const [params] = useSearchParams()
  const q = params.get('q') ?? ''

  return (
    <Sheet title="Caută studenți" intro="Scrie numele întreg sau doar o parte din el. Diacriticele nu contează.">
      <div className="section">
        <SearchForm label="Numele studentului" placeholder="de exemplu Ana sau Popescu" />
      </div>
      {q && <Results q={q} />}
    </Sheet>
  )
}

function Results({ q }) {
  const { me } = useAuth()
  const page = usePage()
  const results = useLoad(() => searchUsers(q, page), [q, page, me?.id])

  return (
    <AsyncView state={results} empty={<p>Niciun student nu are „{q}” în nume. Încearcă o parte mai scurtă.</p>}>
      {(data) => (
        <>
          <p className="section muted">{count(data.total, 'student găsit', 'studenți găsiți')}</p>
          <ul className="list">
            {data.items.map((user) => <UserRow key={user.id} user={user} />)}
          </ul>
          <Pagination data={data} />
        </>
      )}
    </AsyncView>
  )
}
