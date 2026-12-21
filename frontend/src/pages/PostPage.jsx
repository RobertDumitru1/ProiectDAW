import { useNavigate, useParams } from 'react-router-dom'
import { getPost } from '../api/posts'
import AsyncView from '../components/AsyncView'
import PostCard from '../components/PostCard'
import { useAuth } from '../context/AuthContext'
import { useLoad } from '../hooks/useLoad'
import { useTitle } from '../hooks/useTitle'

export default function PostPage() {
  const { id } = useParams()
  const { me } = useAuth()
  const navigate = useNavigate()
  const state = useLoad(() => getPost(id), [id, me?.id])
  useTitle(state.data?.title)

  return (
    <div className="sheet">
      <AsyncView state={state}>
        {(post) => (
          <PostCard
            full
            post={post}
            onChange={state.setData}
            onDelete={() => navigate(`/studenti/${post.author.id}`)}
          />
        )}
      </AsyncView>
    </div>
  )
}
