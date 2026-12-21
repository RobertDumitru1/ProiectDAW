import { acceptFollow, getFollowRequests, rejectFollow } from '../api/users'
import AsyncView from '../components/AsyncView'
import RequestList from '../components/RequestList'
import Sheet from '../components/Sheet'
import { useAuth } from '../context/AuthContext'
import { useToast } from '../context/ToastContext'
import { useLoad } from '../hooks/useLoad'

export default function FollowRequestsPage() {
  const { me, refresh } = useAuth()
  const toast = useToast()
  const state = useLoad(getFollowRequests, [])

  async function answer(action, user, message) {
    await action(user.id)
    toast(message)
    state.reload()
    refresh() // actualizează numărul de lângă „Cereri” din meniu
  }

  return (
    <Sheet title="Cereri de urmărire" intro="După acceptare, studentul îți vede profilul complet și postările.">
      <AsyncView
        state={state}
        empty={
          <p>
            {me.visibility === 'public'
              ? 'Nu ai cereri. Profilul tău este public, deci oricine te poate urmări direct.'
              : 'Nu ai cereri în așteptare.'}
          </p>
        }
      >
        {(data) => (
          <RequestList
            users={data.items}
            onAccept={(user) => answer(acceptFollow, user, 'Cerere acceptată')}
            onReject={(user) => answer(rejectFollow, user, 'Cerere respinsă')}
          />
        )}
      </AsyncView>
    </Sheet>
  )
}
