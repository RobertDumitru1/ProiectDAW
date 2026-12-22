import { Navigate, Outlet, useLocation } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

function toLogin(location) {
  return <Navigate to="/autentificare" replace state={{ from: location.pathname }} />
}

export function GuestOnly() {
  const { me } = useAuth()
  const { state } = useLocation()
  return me ? <Navigate to={state?.from ?? '/'} replace /> : <Outlet />
}

export function UserOnly() {
  const { me } = useAuth()
  const location = useLocation()
  return me ? <Outlet /> : toLogin(location)
}

export function MemberOnly() {
  const { me } = useAuth()
  const location = useLocation()
  if (!me) return toLogin(location)
  return me.profile_complete ? <Outlet /> : <Navigate to="/profil/editare" replace />
}

export function AdminOnly() {
  const { me } = useAuth()
  const location = useLocation()
  if (!me) return toLogin(location)
  return me.role === 'admin' ? <Outlet /> : <Navigate to="/" replace />
}
