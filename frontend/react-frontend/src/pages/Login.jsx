import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext.jsx'
import { buatPassword } from '../api/auth.js'
import { HOME } from '../components/menu.js'
import Alert from '../components/Alert.jsx'

// Halaman 1: Masuk ke SIAKAD.
// Akun baru dari admin belum punya password -> tampil form "Buat password".
export default function Login() {
  const { login } = useAuth()
  const navigate = useNavigate()
  const [mode, setMode] = useState('masuk') // 'masuk' | 'buat'
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [konfirmasi, setKonfirmasi] = useState('')
  const [error, setError] = useState('')
  const [info, setInfo] = useState('')
  const [loading, setLoading] = useState(false)

  async function handleMasuk(e) {
    e.preventDefault()
    setError('')
    setInfo('')
    setLoading(true)
    try {
      const u = await login(username.trim(), password)
      navigate(HOME[u.role], { replace: true })
    } catch (err) {
      if (err.data?.perlu_buat_password) {
        setMode('buat')
        setPassword('')
        setInfo('Akun Anda belum punya password. Silakan buat password terlebih dahulu.')
      } else {
        setError(err.message)
      }
    } finally {
      setLoading(false)
    }
  }

  async function handleBuat(e) {
    e.preventDefault()
    setError('')
    setLoading(true)
    try {
      const res = await buatPassword(username.trim(), password, konfirmasi)
      setMode('masuk')
      setPassword('')
      setKonfirmasi('')
      setInfo(res.pesan)
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  const buat = mode === 'buat'

  return (
    <div className="login-page">
      <div className="login-panel">
        <form className="login-form" onSubmit={buat ? handleBuat : handleMasuk}>
          <h1>{buat ? 'Buat password' : 'Masuk ke SIAKAD'}</h1>
          <p className="muted">{buat ? 'Minimal 8 karakter.' : 'Masukkan username dan password'}</p>

          <Alert type="sukses">{info}</Alert>
          <Alert>{error}</Alert>

          <label className="field">
            <span>Username</span>
            <input
              className="input"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              autoComplete="username"
              disabled={buat}
              required
            />
          </label>
          <label className="field">
            <span>Password</span>
            <input
              className="input"
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              autoComplete={buat ? 'new-password' : 'current-password'}
              minLength={buat ? 8 : undefined}
              required
            />
          </label>
          {buat && (
            <label className="field">
              <span>Ulangi password</span>
              <input
                className="input"
                type="password"
                value={konfirmasi}
                onChange={(e) => setKonfirmasi(e.target.value)}
                autoComplete="new-password"
                required
              />
            </label>
          )}

          <button className="btn btn-primary btn-block" disabled={loading}>
            {loading ? 'Memproses...' : buat ? 'Simpan password' : 'Masuk'}
          </button>
          {buat && (
            <button type="button" className="btn btn-link" onClick={() => setMode('masuk')}>
              Kembali ke halaman masuk
            </button>
          )}
        </form>
      </div>
    </div>
  )
}