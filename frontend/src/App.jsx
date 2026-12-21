import { Route, Routes } from 'react-router-dom'

import { AuthProvider } from './context/AuthContext'
import { ToastProvider } from './context/ToastContext'
import Layout from './components/Layout'
import { AdminOnly, GuestOnly, MemberOnly, UserOnly } from './components/Guards'

import AdminPage from './pages/AdminPage'
import FollowRequestsPage from './pages/FollowRequestsPage'
import GroupFormPage from './pages/GroupFormPage'
import GroupPage from './pages/GroupPage'
import GroupsPage from './pages/GroupsPage'
import HomePage from './pages/HomePage'
import LoginPage from './pages/LoginPage'
import NotFoundPage from './pages/NotFoundPage'
import PostFormPage from './pages/PostFormPage'
import PostPage from './pages/PostPage'
import ProfileFormPage from './pages/ProfileFormPage'
import ProfilePage from './pages/ProfilePage'
import RegisterPage from './pages/RegisterPage'
import SearchPage from './pages/SearchPage'

export default function App() {
  return (
    <ToastProvider>
      <AuthProvider>
        <Routes>
          <Route element={<Layout />}>
            {/* Oricine, inclusiv vizitatorii */}
            <Route index element={<HomePage />} />
            <Route path="cautare" element={<SearchPage />} />
            <Route path="studenti/:id" element={<ProfilePage />} />
            <Route path="postari/:id" element={<PostPage />} />

            <Route element={<GuestOnly />}>
              <Route path="autentificare" element={<LoginPage />} />
              <Route path="inregistrare" element={<RegisterPage />} />
            </Route>

            {/* Cu autentificare */}
            <Route element={<UserOnly />}>
              <Route path="profil/editare" element={<ProfileFormPage />} />
              <Route path="grupuri" element={<GroupsPage />} />
              <Route path="grupuri/:id" element={<GroupPage />} />
            </Route>

            {/* Cu autentificare și profil completat */}
            <Route element={<MemberOnly />}>
              <Route path="postari/noua" element={<PostFormPage />} />
              <Route path="postari/:id/editare" element={<PostFormPage />} />
              <Route path="cereri" element={<FollowRequestsPage />} />
              <Route path="grupuri/nou" element={<GroupFormPage />} />
            </Route>

            <Route element={<AdminOnly />}>
              <Route path="administrare" element={<AdminPage />} />
            </Route>

            <Route path="*" element={<NotFoundPage />} />
          </Route>
        </Routes>
      </AuthProvider>
    </ToastProvider>
  )
}
