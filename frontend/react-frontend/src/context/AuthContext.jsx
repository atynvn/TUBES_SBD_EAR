import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react'
import { setUnauthorizedHandler, tokenStore } from '../api/client.js'
import { login as apiLogin } from '../api/auth.js'

// Menyimpan siapa yang sedang login (token, role, nama) untuk seluruh aplikasi.
const AuthContext = createContext(null)
const USER_KEY = 'siakad_user'

function bacaUser() {
  try {
    const u = JSON.parse(localStorage.getItem(USER_KEY))
    if (u && tokenStore.get() && new Date(u.kedaluwarsa) > new Date()) return u
  } catch {
    /* data rusak: anggap belum login */
  }
  tokenStore.clear()
  localStorage.removeItem(USER_KEY)
  return null
}

export function AuthProvider({ children }) {
  const [user, setUser] = useState(bacaUser)

  const logout = useCallback(() => {
    tokenStore.clear()
    localStorage.removeItem(USER_KEY)
    setUser(null)
  }, [])

  const login = useCallback(async (username, password) => {
    const res = await apiLogin(username, password)
    const u = { role: res.role, nama: res.nama, kedaluwarsa: res.kedaluwarsa }
    tokenStore.set(res.token)
    localStorage.setItem(USER_KEY, JSON.stringify(u))
    setUser(u)
    return u
  }, [])

  // Token kedaluwarsa di tengah jalan -> keluar otomatis
  useEffect(() => setUnauthorizedHandler(logout), [logout])

  const value = useMemo(() => ({ user, login, logout }), [user, login, logout])
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

// eslint-disable-next-line react-refresh/only-export-components
export const useAuth = () => useContext(AuthContext)