import { BookOpen, LogOut, Search, Shield, UserPlus, UserRound, UsersRound } from 'lucide-react'
import { useEffect } from 'react'
import { Link, NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom'
import { USE_MOCK } from '../api/client'
import { useAuth } from '../context/AuthContext'
import { useAction } from '../hooks/useAction'

export default function Layout() {
  const { me, ready, serverError, logout } = useAuth()
  const { pathname } = useLocation()
  const navigate = useNavigate()
  const [run, busy] = useAction()

  useEffect(() => {
    window.scrollTo(0, 0)
  }, [pathname])

  const handleLogout = () => run(async () => {
    await logout()
    navigate('/')
  })

  return (
    <>
      <a className="skip-link" href="#continut">Sari la conținut</a>
      {USE_MOCK && <DemoBar />}

      <header className="topbar">
        <div className="topbar-inner">
          <Link className="logo" to="/">StudyHub</Link>
          <nav className="nav" aria-label="Navigare principală">
            {me?.profile_complete && <NavItem to="/" icon={BookOpen} label="Flux" end />}
            <NavItem to="/cautare" icon={Search} label="Caută" />
            {me && <NavItem to="/grupuri" icon={UsersRound} label="Grupuri" />}
            {me?.profile_complete && (
              <NavItem to="/cereri" icon={UserPlus} label="Cereri" badge={me.pending_requests} />
            )}
            {me?.role === 'admin' && <NavItem to="/administrare" icon={Shield} label="Administrare" />}
            {me && (
              <NavItem
                to={me.profile_complete ? `/studenti/${me.id}` : '/profil/editare'}
                icon={UserRound}
                label="Profil"
              />
            )}
          </nav>
          <div className="topbar-actions">
            {me && (
              <button className="topbar-button" onClick={handleLogout} disabled={busy}>
                <LogOut size={18} aria-hidden="true" />
                <span>Ieși din cont</span>
              </button>
            )}
            {ready && !me && (
              <>
                <Link className="topbar-button" to="/autentificare">Intră în cont</Link>
                <Link className="topbar-button topbar-button-main" to="/inregistrare">Creează cont</Link>
              </>
            )}
          </div>
        </div>
      </header>

      {serverError && <p className="server-error" role="alert">{serverError}</p>}

      <main id="continut" className="main">
        {/* Așteptăm răspunsul la GET /me, altfel paginile protejate ar trimite la autentificare. */}
        {ready ? <Outlet /> : <p className="status" role="status">Se încarcă…</p>}
      </main>
    </>
  )
}

function NavItem({ icon: Icon, label, badge, ...link }) {
  return (
    <NavLink className="nav-item" {...link}>
      <Icon size={20} aria-hidden="true" />
      <span>{label}</span>
      {badge > 0 && <span className="badge" aria-label={`${badge} în așteptare`}>{badge}</span>}
    </NavLink>
  )
}

function DemoBar() {
  async function reset() {
    const { resetMock } = await import('../mock/server')
    resetMock()
    window.location.reload()
  }
  return (
    <div className="demo-bar">
      <span>Mod demo: persoanele sunt inventate, iar datele stau doar în acest browser.</span>
      <button onClick={reset}>Resetează datele</button>
    </div>
  )
}
