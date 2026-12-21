import { Link, useNavigate, useParams } from 'react-router-dom'
import {
  acceptMember, deleteGroup, getGroup, getGroupRequests, joinGroup, leaveGroup, rejectMember, removeMember,
} from '../api/groups'
import AsyncView from '../components/AsyncView'
import ConfirmButton from '../components/ConfirmButton'
import RequestList from '../components/RequestList'
import UserRow from '../components/UserRow'
import { useAuth } from '../context/AuthContext'
import { useToast } from '../context/ToastContext'
import { useAction } from '../hooks/useAction'
import { useLoad } from '../hooks/useLoad'
import { useTitle } from '../hooks/useTitle'
import { formatDate } from '../lib/format'

export default function GroupPage() {
  const { id } = useParams()
  const state = useLoad(() => getGroup(id), [id])
  useTitle(state.data?.name)

  return (
    <article className="sheet">
      <AsyncView state={state}>
        {(group) => (
          <>
            <GroupHead group={group} onChange={state.reload} />
            {group.my_status === 'moderator' && <Requests group={group} onChange={state.reload} />}
            <Members group={group} onChange={state.reload} />
          </>
        )}
      </AsyncView>
    </article>
  )
}

function GroupHead({ group, onChange }) {
  const { me } = useAuth()
  const navigate = useNavigate()
  const toast = useToast()
  const [run, busy] = useAction()

  const join = () => run(async () => {
    await joinGroup(group.id)
    toast('Cerere trimisă moderatorului')
    onChange()
  })
  const cancel = () => run(async () => {
    await leaveGroup(group.id)
    toast('Cerere anulată')
    onChange()
  })
  const canDelete = group.my_status === 'moderator' || me.role === 'admin'

  return (
    <header className="sheet-head">
      <div>
        <h1>{group.name}</h1>
        <p className="post-meta">
          <mark className="kind kind-rezumat">{group.subject}</mark>
          <span className="muted">creat pe {formatDate(group.created_at)}</span>
        </p>
        <p className="intro">{group.description}</p>
        <p>
          Moderator: <Link to={`/studenti/${group.moderator.id}`}>{group.moderator.full_name}</Link>
        </p>
        <div className="actions">
          {group.my_status === 'none' && me.profile_complete && (
            <button className="button button-main" onClick={join} disabled={busy}>Cere să te alături</button>
          )}
          {group.my_status === 'pending' && (
            <>
              <span>Cererea ta așteaptă răspunsul moderatorului.</span>
              <button className="button" onClick={cancel} disabled={busy}>Anulează cererea</button>
            </>
          )}
          {group.my_status === 'accepted' && (
            <ConfirmButton
              label="Părăsește grupul"
              title="Părăsești grupul?"
              message="Ca să revii, va trebui să trimiți o cerere nouă."
              onConfirm={async () => {
                await leaveGroup(group.id)
                toast('Ai părăsit grupul')
                onChange()
              }}
            />
          )}
          {canDelete && (
            <ConfirmButton
              label="Șterge grupul"
              title="Ștergi grupul?"
              message={`„${group.name}” dispare definitiv pentru toți membrii.`}
              onConfirm={async () => {
                await deleteGroup(group.id)
                toast('Grup șters')
                navigate('/grupuri')
              }}
            />
          )}
        </div>
      </div>
    </header>
  )
}

function Requests({ group, onChange }) {
  const toast = useToast()
  const state = useLoad(() => getGroupRequests(group.id), [group.id])

  async function answer(action, user, message) {
    await action(group.id, user.id)
    toast(message)
    state.reload()
    onChange()
  }

  return (
    <section>
      <div className="section"><h2>Cereri de alăturare</h2></div>
      <AsyncView state={state} empty={<p>Nu sunt cereri în așteptare.</p>}>
        {(data) => (
          <RequestList
            users={data.items}
            onAccept={(user) => answer(acceptMember, user, `${user.full_name} a intrat în grup`)}
            onReject={(user) => answer(rejectMember, user, 'Cerere respinsă')}
          />
        )}
      </AsyncView>
    </section>
  )
}

function Members({ group, onChange }) {
  const toast = useToast()
  const isModerator = group.my_status === 'moderator'

  return (
    <section>
      <div className="section"><h2>Membri ({group.members.length})</h2></div>
      <ul className="list">
        {group.members.map((user) => (
          <UserRow key={user.id} user={user}>
            {user.id === group.moderator.id && <span className="muted">moderator</span>}
            {isModerator && user.id !== group.moderator.id && (
              <ConfirmButton
                label="Elimină"
                title={`Elimini membrul ${user.full_name}?`}
                message="Pierde accesul la grup, dar poate trimite o cerere nouă."
                onConfirm={async () => {
                  await removeMember(group.id, user.id)
                  toast('Membru eliminat')
                  onChange()
                }}
              />
            )}
          </UserRow>
        ))}
      </ul>
    </section>
  )
}
