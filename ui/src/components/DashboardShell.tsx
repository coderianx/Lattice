import type { ReactNode } from 'react'
import { Navigate } from 'react-router-dom'
import Sidebar from './Sidebar'
import { isLoggedIn } from '../lib/auth'

// DashboardShell is the signed-in chrome shared by every app page: the
// session gate, the sidebar and the content column. Top-level pages
// outside /dashboard (like /@username) wrap themselves in it so the
// gate and the layout live in exactly one place.
export default function DashboardShell({ children }: { children: ReactNode }) {
  if (!isLoggedIn()) {
    return <Navigate to="/login" replace />
  }

  return (
    <div className="flex min-h-screen flex-col md:flex-row">
      <Sidebar />
      <main className="flex-1 px-6 py-10 md:px-12 md:py-16">{children}</main>
    </div>
  )
}
