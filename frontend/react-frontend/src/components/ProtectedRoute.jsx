import { Navigate, Outlet } from 'react-router-dom'
import { useAuth } from '../context/AuthContext.jsx'
import { HOME } from './menu.js'

// Hanya bisa dibuka jika sudah login DAN role-nya sesuai.
export default function ProtectedRoute({ role }) {
  const { user } = useAuth()
  if (!user) return <Navigate to="/login" replace />
  if (role && user.role !== role) return <Navigate to={HOME[user.role]} replace />
  return <Outlet />
}