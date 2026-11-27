import { Navigate, Route, Routes } from 'react-router-dom'
import DashboardShell from '../components/DashboardShell'
import PostDetailView from '../components/PostDetailView'
import PostsView from '../components/PostsView'
import ProfileView from '../components/ProfileView'

// Dashboard wires the signed-in routes under /dashboard inside the
// shared app shell.
export default function Dashboard() {
  return (
    <DashboardShell>
      <Routes>
        <Route index element={<ProfileView />} />
        <Route path="posts" element={<PostsView />} />
        <Route path="posts/:id" element={<PostDetailView />} />
        <Route path="*" element={<Navigate to="/dashboard" replace />} />
      </Routes>
    </DashboardShell>
  )
}
