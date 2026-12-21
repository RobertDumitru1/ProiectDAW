import { Heart, Pencil, Trash2 } from 'lucide-react'
import { Link, useNavigate } from 'react-router-dom'
import { deletePost, likePost, unlikePost } from '../api/posts'
import { useAuth } from '../context/AuthContext'
import { useToast } from '../context/ToastContext'
import { useAction } from '../hooks/useAction'
import { count, formatDate, formatTime, KINDS, preview } from '../lib/format'
import Avatar from './Avatar'
import ConfirmButton from './ConfirmButton'

const PREVIEW = 320

// onChange(post) după like, onDelete() după ștergere. `full` arată tot textul.
export default function PostCard({ post, onChange, onDelete, full }) {
  const { me } = useAuth()
  const navigate = useNavigate()
  const toast = useToast()
  const [run, busy] = useAction()

  const isAuthor = me?.id === post.author.id
  const isLong = !full && post.content.length > PREVIEW
  const Title = full ? 'h1' : 'h2'

  function toggleLike() {
    if (!me) return navigate('/autentificare', { state: { from: `/postari/${post.id}` } })
    if (!me.profile_complete) return navigate('/profil/editare')
    run(async () => {
      if (post.liked_by_me) await unlikePost(post.id)
      else await likePost(post.id)
      onChange({
        ...post,
        liked_by_me: !post.liked_by_me,
        likes_count: post.likes_count + (post.liked_by_me ? -1 : 1),
      })
    })
  }

  async function handleDelete() {
    await deletePost(post.id)
    toast('Postare ștearsă')
    onDelete()
  }

  return (
    <article className="row post">
      <div className="margin">
        <Link to={`/studenti/${post.author.id}`} tabIndex={-1} aria-hidden="true">
          <Avatar user={post.author} />
        </Link>
      </div>
      <div className="row-body">
        <p className="muted">
          <Link className="author" to={`/studenti/${post.author.id}`}>{post.author.full_name}</Link>{' '}
          <time dateTime={new Date(post.created_at * 1000).toISOString()} title={formatDate(post.created_at)}>
            {formatTime(post.created_at)}
          </time>
        </p>
        <Title className="post-title">
          {full ? post.title : <Link to={`/postari/${post.id}`}>{post.title}</Link>}
        </Title>
        <p className="post-meta">
          <mark className={`kind kind-${post.kind}`}>{KINDS[post.kind]}</mark>
          <span>{post.subject}</span>
        </p>
        {/* React afișează textul ca text, niciodată ca HTML, deci un script publicat nu se execută. */}
        <div className="post-content">
          {isLong ? preview(post.content, PREVIEW) : post.content}
        </div>
        {isLong && <Link to={`/postari/${post.id}`}>Citește tot materialul</Link>}

        <div className="post-actions">
          <button
            className={post.liked_by_me ? 'like liked' : 'like'}
            onClick={toggleLike}
            disabled={busy}
            aria-pressed={post.liked_by_me}
            aria-label={`Like, ${count(post.likes_count, 'apreciere', 'aprecieri')}`}
          >
            <Heart size={19} aria-hidden="true" fill={post.liked_by_me ? 'currentColor' : 'none'} />
            Like
            <span>{post.likes_count}</span>
          </button>
          {isAuthor && (
            <Link className="link-button" to={`/postari/${post.id}/editare`}>
              <Pencil size={17} aria-hidden="true" /> Modifică
            </Link>
          )}
          {(isAuthor || me?.role === 'admin') && (
            <ConfirmButton
              small
              icon={Trash2}
              label="Șterge"
              title="Ștergi postarea?"
              message={`„${post.title}” dispare definitiv, împreună cu aprecierile ei.`}
              onConfirm={handleDelete}
            />
          )}
        </div>
      </div>
    </article>
  )
}
