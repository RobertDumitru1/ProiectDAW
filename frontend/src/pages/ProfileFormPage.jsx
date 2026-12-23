import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { updateProfile, uploadAvatar } from '../api/users'
import Avatar from '../components/Avatar'
import Field from '../components/Field'
import Sheet from '../components/Sheet'
import { useAuth } from '../context/AuthContext'
import { useToast } from '../context/ToastContext'
import { useForm } from '../hooks/useForm'
import { AVATAR_TYPES, validateAvatar, validateProfile } from '../lib/validate'

export default function ProfileFormPage() {
  const { me, setMe } = useAuth()
  const navigate = useNavigate()
  const toast = useToast()
  const isFirstTime = !me.profile_complete

  const form = useForm({
    email: me.email,
    full_name: me.full_name,
    bio: me.bio,
    faculty: me.faculty,
    study_year: me.study_year ?? '',
    visibility: me.visibility,
  })
  const { values, errors } = form
  const [file, setFile] = useState(null)
  const [preview, setPreview] = useState('')

  useEffect(() => {
    if (!file) return
    const url = URL.createObjectURL(file)
    setPreview(url)
    return () => URL.revokeObjectURL(url)
  }, [file])

  function chooseFile(event) {
    const chosen = event.target.files[0]
    if (!chosen) return
    const problem = validateAvatar(chosen)
    form.setErrors((e) => ({ ...e, avatar: problem || undefined }))
    if (!problem) setFile(chosen)
  }

  const validate = (v) => validateProfile(v, Boolean(file || me.avatar_url))

  async function send(v) {
    if (file) await uploadAvatar(file)
    const updated = await updateProfile({
      ...v,
      email: v.email.trim(),
      study_year: Number(v.study_year),
    })
    setMe(updated)
    toast('Profil salvat')
    navigate(isFirstTime ? '/' : `/studenti/${updated.id}`)
  }

  const explain = (error) =>
    error.status === 409 ? { email: 'Există deja un cont cu acest email.' } : null

  return (
    <Sheet
      title={isFirstTime ? 'Completează-ți profilul' : 'Modifică profilul'}
      intro={isFirstTime ? 'Toate câmpurile sunt obligatorii. După aceea poți publica, urmări colegi și intra în grupuri.' : ''}
    >
      <form className="form" onSubmit={form.submit(validate, send, explain)} noValidate>
        {errors.form && <p className="error" role="alert">{errors.form}</p>}

        <div className="field">
          <span className="label">Fotografie de profil</span>
          <div className="avatar-picker">
            <Avatar user={{ ...me, avatar_url: preview || me.avatar_url }} size={88} />
            <label className="button file-button">
              {preview || me.avatar_url ? 'Schimbă fotografia' : 'Alege o fotografie'}
              <input type="file" accept={AVATAR_TYPES.join(',')} onChange={chooseFile} />
            </label>
          </div>
          <p className="hint">JPEG, PNG sau WebP, cel mult 2 MB. O vede oricine, și când profilul este privat.</p>
          {errors.avatar && <p className="error">{errors.avatar}</p>}
        </div>

        <Field label="Nume complet" autoComplete="name" {...form.field('full_name')} />
        <Field label="Email" type="email" autoComplete="email"
          hint="Nu apare pe profilul tău." {...form.field('email')} />
        <Field as="textarea" rows={3} label="Descriere"
          hint="Ce studiezi, la ce te pricepi, ce cauți." {...form.field('bio')} />
        <Field label="Facultate" {...form.field('faculty')} />
        <Field as="select" label="An de studiu" {...form.field('study_year')}>
          <option value="" disabled>Alege anul</option>
          {[1, 2, 3, 4, 5, 6].map((year) => <option key={year} value={year}>Anul {year}</option>)}
        </Field>

        <fieldset className="field choices">
          <legend>Cine îți vede profilul</legend>
          <Choice name="visibility" value="public" current={values.visibility} onChange={form.change}
            label="Public" hint="Oricine vede facultatea, anul, grupurile și postările tale." />
          <Choice name="visibility" value="private" current={values.visibility} onChange={form.change}
            label="Privat" hint="Oricine vede doar numele, descrierea și fotografia. Restul îl văd urmăritorii pe care îi accepți." />
        </fieldset>
        {me.visibility === 'private' && values.visibility === 'public' && me.pending_requests > 0 && (
          <p className="hint">La salvare, cererile de urmărire în așteptare vor fi acceptate automat.</p>
        )}

        <div className="actions">
          <button className="button button-main" disabled={form.busy}>Salvează profilul</button>
          {!isFirstTime && (
            <button type="button" className="button" onClick={() => navigate(-1)}>Renunță</button>
          )}
        </div>
      </form>
    </Sheet>
  )
}

function Choice({ name, value, current, onChange, label, hint }) {
  return (
    <label className="choice">
      <input type="radio" name={name} value={value} checked={current === value} onChange={onChange} />
      <span>
        <strong>{label}</strong>
        <span className="hint">{hint}</span>
      </span>
    </label>
  )
}
