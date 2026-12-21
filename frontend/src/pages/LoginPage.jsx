import { Link, useLocation } from 'react-router-dom'
import { USE_MOCK } from '../api/client'
import Field from '../components/Field'
import Sheet from '../components/Sheet'
import { useAuth } from '../context/AuthContext'
import { useForm } from '../hooks/useForm'
import { validateLogin } from '../lib/validate'
import { DEMO_ACCOUNTS, DEMO_PASSWORD } from '../mock/seed'

export default function LoginPage() {
  const { login } = useAuth()
  const { state } = useLocation()
  const form = useForm({ email: '', password: '' })

  // După autentificare, GuestOnly face singur redirecționarea.
  const send = ({ email, password }) => login(email.trim(), password)
  const explain = (error) =>
    error.status === 401 ? { form: 'Emailul sau parola nu sunt corecte.' } : null

  return (
    <Sheet title="Intră în cont">
      <form className="form" onSubmit={form.submit(validateLogin, send, explain)} noValidate>
        {form.errors.form && <p className="error" role="alert">{form.errors.form}</p>}
        <Field label="Email" type="email" autoComplete="email" {...form.field('email')} />
        <Field label="Parolă" type="password" autoComplete="current-password" {...form.field('password')} />
        <div className="actions">
          <button className="button button-main" disabled={form.busy}>Intră în cont</button>
          <Link to="/inregistrare" state={state}>Nu am cont</Link>
        </div>
      </form>

      {USE_MOCK && (
        <section className="section">
          <h2>Conturi demo</h2>
          <p className="muted">Parola pentru toate este {DEMO_PASSWORD}.</p>
          <div className="actions">
            {DEMO_ACCOUNTS.map((account) => (
              <button
                key={account.email}
                type="button"
                className="button"
                onClick={() => login(account.email, DEMO_PASSWORD)}
              >
                {account.label}
              </button>
            ))}
          </div>
        </section>
      )}
    </Sheet>
  )
}
