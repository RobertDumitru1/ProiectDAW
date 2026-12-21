import { Link, useLocation } from 'react-router-dom'
import { register } from '../api/auth'
import Field from '../components/Field'
import Sheet from '../components/Sheet'
import { useAuth } from '../context/AuthContext'
import { useForm } from '../hooks/useForm'
import { validateRegister } from '../lib/validate'

export default function RegisterPage() {
  const { login } = useAuth()
  const { state } = useLocation()
  const form = useForm({ email: '', password: '', confirm: '' })

  async function send(values) {
    const email = values.email.trim()
    await register(email, values.password)
    await login(email, values.password)
    // HomePage vede că profilul nu este completat și deschide formularul.
  }
  const explain = (error) =>
    error.status === 409 ? { email: 'Există deja un cont cu acest email.' } : null

  return (
    <Sheet title="Creează cont" intro="După înregistrare îți completezi profilul de student.">
      <form className="form" onSubmit={form.submit(validateRegister, send, explain)} noValidate>
        {form.errors.form && <p className="error" role="alert">{form.errors.form}</p>}
        <Field label="Email" type="email" autoComplete="email"
          hint="Nu apare pe profilul tău." {...form.field('email')} />
        <Field label="Parolă" type="password" autoComplete="new-password"
          hint="Cel puțin 8 caractere." {...form.field('password')} />
        <Field label="Repetă parola" type="password" autoComplete="new-password" {...form.field('confirm')} />
        <div className="actions">
          <button className="button button-main" disabled={form.busy}>Creează cont</button>
          <Link to="/autentificare" state={state}>Am deja cont</Link>
        </div>
      </form>
    </Sheet>
  )
}
