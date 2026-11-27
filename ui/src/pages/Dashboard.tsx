import { Navigate, Route, Routes } from 'react-router-dom'
import PostsView from '../components/PostsView'
import PostDetailView from '../components/PostDetailView'
import ProfileView from '../components/ProfileView'
import Sidebar from '../components/Sidebar'
import { isLoggedIn } from '../lib/auth'

export default function Dashboard() {
  if (!isLoggedIn()) {
    return <Navigate to="/login" replace />
  }

  return (
    <div className="flex min-h-screen flex-col md:flex-row">
      <Sidebar />

      <main className="flex-1 px-6 py-10 md:px-12 md:py-16">
        <Routes>
          <Route index element={<ProfileView />} />
          <Route path="posts" element={<PostsView />} />
          <Route path="posts/:id" element={<PostDetailView />} />
          <Route path="*" element={<Navigate to="/dashboard" replace />} />
        </Routes>
      </main>
    </div>
  )
}
