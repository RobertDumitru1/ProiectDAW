import { Link, useSearchParams } from 'react-router-dom'
import { getGroups } from '../api/groups'
import AsyncView from '../components/AsyncView'
import Avatar from '../components/Avatar'
import Pagination, { usePage } from '../components/Pagination'
import SearchForm from '../components/SearchForm'
import Sheet from '../components/Sheet'
import { useAuth } from '../context/AuthContext'
import { useLoad } from '../hooks/useLoad'
import { count } from '../lib/format'

const STATUS = {
  moderator: 'ești moderator',
  accepted: 'ești membru',
  pending: 'cerere trimisă',
}

export default function GroupsPage() {
  const { me } = useAuth()
  const [params] = useSearchParams()
  const q = params.get('q') ?? ''
  const page = usePage()
  const state = useLoad(() => getGroups(q, page), [q, page])

  return (
    <Sheet
      title="Grupuri de studiu"
      intro="Pregătiți împreună aceeași materie."
      action={me.profile_complete && <Link className="button button-main" to="/grupuri/nou">Creează un grup</Link>}
    >
      <div className="section">
        <SearchForm label="Denumirea sau materia" placeholder="Denumire sau materie" />
      </div>
      <AsyncView
        state={state}
        empty={<p>{q ? `Niciun grup nu se potrivește cu „${q}”.` : 'Nu există încă niciun grup. Creează-l pe primul.'}</p>}
      >
        {(data) => (
          <>
            <ul className="list">
              {data.items.map((group) => <GroupRow key={group.id} group={group} />)}
            </ul>
            <Pagination data={data} />
          </>
        )}
      </AsyncView>
    </Sheet>
  )
}

function GroupRow({ group }) {
  return (
    <li className="row">
      <div className="margin"><Avatar user={group.moderator} /></div>
      <div className="row-body">
        <h2 className="post-title"><Link to={`/grupuri/${group.id}`}>{group.name}</Link></h2>
        <p className="post-meta">
          <span>{group.subject}</span>
          <span className="muted">{count(group.members_count, 'membru', 'membri')}</span>
          {STATUS[group.my_status] && <mark className="kind kind-rezumat">{STATUS[group.my_status]}</mark>}
        </p>
        <p>{group.description}</p>
        <p className="muted">Moderator: {group.moderator.full_name}</p>
      </div>
    </li>
  )
}
