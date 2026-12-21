import { NavLink, Outlet } from 'react-router-dom'
import { useAuth } from '../context/AuthContext.jsx'
import { MENU } from './menu.js'

// Kerangka halaman setelah login: sidebar kiri + isi halaman di kanan.
export default function Layout() {
  const { user, logout } = useAuth()
  const menu = MENU[user.role]

  return (
    <div className="layout">
      <aside className="sidebar">
        <div className="brand">SIAKAD Kampus</div>
        <div className="brand-sub">
          {menu.label}: {user.nama}
        </div>
        <nav className="nav">
          {menu.items.map((m) => (
            <NavLink key={m.to} to={m.to} className="nav-link">
              {m.label}
            </NavLink>
          ))}
        </nav>
        <button type="button" className="nav-link logout" onClick={logout}>
          Keluar
        </button>
      </aside>
      <main className="content">
        <Outlet />
      </main>
    </div>
  )
}