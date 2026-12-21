import { useNavigate, useParams } from 'react-router-dom'
import { createPost, getPost, updatePost } from '../api/posts'
import AsyncView from '../components/AsyncView'
import Field from '../components/Field'
import Sheet from '../components/Sheet'
import { useAuth } from '../context/AuthContext'
import { useToast } from '../context/ToastContext'
import { useForm } from '../hooks/useForm'
import { useLoad } from '../hooks/useLoad'
import { KINDS } from '../lib/format'
import { validatePost } from '../lib/validate'

const EMPTY = { kind: 'rezumat', title: '', subject: '', content: '' }

// Aceeași pagină pentru /postari/noua și /postari/:id/editare.
export default function PostFormPage() {
  const { id } = useParams()
  return (
    <Sheet title={id ? 'Modifică materialul' : 'Publică un material'}>
      {id ? <EditPost id={id} /> : <PostForm initial={EMPTY} onSave={createPost} button="Publică" />}
    </Sheet>
  )
}

function EditPost({ id }) {
  const { me } = useAuth()
  const state = useLoad(() => getPost(id), [id])
  return (
    <AsyncView state={state}>
      {(post) => post.author.id === me.id
        ? <PostForm initial={post} onSave={(values) => updatePost(id, values)} button="Salvează" />
        : <div className="notice"><p>Poți modifica doar postările tale.</p></div>}
    </AsyncView>
  )
}

function PostForm({ initial, onSave, button }) {
  const navigate = useNavigate()
  const toast = useToast()
  const form = useForm({
    kind: initial.kind,
    title: initial.title,
    subject: initial.subject,
    content: initial.content,
  })

  async function send(values) {
    const post = await onSave(values)
    toast(button === 'Publică' ? 'Material publicat' : 'Material salvat')
    navigate(`/postari/${post.id}`, { replace: true })
  }

  return (
    <form className="form" onSubmit={form.submit(validatePost, send)} noValidate>
      {form.errors.form && <p className="error" role="alert">{form.errors.form}</p>}
      <fieldset className="field">
        <legend>Ce publici</legend>
        <div className="kinds">
          {Object.entries(KINDS).map(([kind, label]) => (
            <label key={kind}>
              <input type="radio" name="kind" value={kind}
                checked={form.values.kind === kind} onChange={form.change} />
              <span className={`kind kind-${kind}`}>{label}</span>
            </label>
          ))}
        </div>
      </fieldset>
      <Field label="Titlu" {...form.field('title')} />
      <Field label="Materie" placeholder="de exemplu Sisteme de operare" {...form.field('subject')} />
      <Field as="textarea" rows={14} label="Conținut" {...form.field('content')} />
      <div className="actions">
        <button className="button button-main" disabled={form.busy}>{button}</button>
        <button type="button" className="button" onClick={() => navigate(-1)}>Renunță</button>
      </div>
    </form>
  )
}
