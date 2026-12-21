import { Link } from 'react-router-dom'
import { deleteAccount, getAccounts } from '../api/admin'
import AsyncView from '../components/AsyncView'
import Avatar from '../components/Avatar'
import ConfirmButton from '../components/ConfirmButton'
import Pagination, { usePage } from '../components/Pagination'
import Sheet from '../components/Sheet'
import { useToast } from '../context/ToastContext'
import { useLoad } from '../hooks/useLoad'
import { count, formatDate } from '../lib/format'

export default function AdminPage() {
  const page = usePage()
  const toast = useToast()
  const state = useLoad(() => getAccounts(page), [page])

  return (
    <Sheet
      title="Administrare"
      intro="Conturile din platformă. Postările se șterg de pe profilul autorului, iar grupurile din pagina lor."
    >
      <AsyncView state={state} empty={<p>Nu există conturi pe această pagină.</p>}>
        {(data) => (
          <>
            <p className="section muted">{count(data.total, 'cont', 'conturi')}</p>
            <ul className="list">
              {data.items.map((user) => (
                <li className="row" key={user.id}>
                  <div className="margin"><Avatar user={user} /></div>
                  <div className="row-body row-split">
                    <div>
                      <h3>
                        {user.profile_complete
                          ? <Link to={`/studenti/${user.id}`}>{user.full_name}</Link>
                          : user.full_name || 'Profil necompletat'}
                      </h3>
                      <p>{user.email}</p>
                      <p className="muted">
                        {user.role === 'admin' ? 'administrator' : `student, profil ${user.visibility === 'public' ? 'public' : 'privat'}`}
                        {', cont creat pe '}{formatDate(user.created_at)}
                      </p>
                    </div>
                    {user.role !== 'admin' && (
                      <ConfirmButton
                        label="Șterge contul"
                        title={`Ștergi contul ${user.email}?`}
                        message="Dispar definitiv și postările, aprecierile și grupurile pe care le moderează."
                        onConfirm={async () => {
                          await deleteAccount(user.id)
                          toast('Cont șters')
                          state.reload()
                        }}
                      />
                    )}
                  </div>
                </li>
              ))}
            </ul>
            <Pagination data={data} />
          </>
        )}
      </AsyncView>
    </Sheet>
  )
}
