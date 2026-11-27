import { Navigate, Route, Routes } from 'react-router-dom'
import Dashboard from './pages/Dashboard'
import Login from './pages/Login'
import Register from './pages/Register'
import UserProfile from './pages/UserProfile'

export default function App() {
  return (
    <Routes>
      <Route path="/register" element={<Register />} />
      <Route path="/login" element={<Login />} />
      <Route path="/dashboard/*" element={<Dashboard />} />
      {/* React Router v7 only compiles params directly after a slash, so
          a literal "/@:username" pattern matches nothing (the param
          compiles as plain text and every /@name URL falls to the
          catch-all). The route takes the whole top-level segment instead
          and the page owns the "@" convention. */}
      <Route path="/:handle" element={<UserProfile />} />
      <Route path="*" element={<Navigate to="/login" replace />} />
    </Routes>
  )
}
