import { useNavigate } from 'react-router-dom'
import { createGroup } from '../api/groups'
import Field from '../components/Field'
import Sheet from '../components/Sheet'
import { useToast } from '../context/ToastContext'
import { useForm } from '../hooks/useForm'
import { validateGroup } from '../lib/validate'

export default function GroupFormPage() {
  const navigate = useNavigate()
  const toast = useToast()
  const form = useForm({ name: '', subject: '', description: '' })

  async function send(values) {
    const group = await createGroup(values)
    toast('Grup creat')
    navigate(`/grupuri/${group.id}`, { replace: true })
  }

  return (
    <Sheet title="Creează un grup" intro="Devii moderator: tu accepți cererile și poți elimina membri.">
      <form className="form" onSubmit={form.submit(validateGroup, send)} noValidate>
        {form.errors.form && <p className="error" role="alert">{form.errors.form}</p>}
        <Field label="Denumire" {...form.field('name')} />
        <Field label="Materie" placeholder="de exemplu Analiză matematică" {...form.field('subject')} />
        <Field as="textarea" rows={4} label="Descriere"
          hint="Ce pregătiți și cum lucrați." {...form.field('description')} />
        <div className="actions">
          <button className="button button-main" disabled={form.busy}>Creează grupul</button>
          <button type="button" className="button" onClick={() => navigate(-1)}>Renunță</button>
        </div>
      </form>
    </Sheet>
  )
}
