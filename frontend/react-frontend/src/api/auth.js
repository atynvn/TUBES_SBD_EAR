import { api } from './client.js'

export const login = (username, password) => api.post('/login', { username, password })
export const buatPassword = (username, password, konfirmasi) =>
  api.post('/buat-password', { username, password, konfirmasi })

// Data umum untuk dropdown
export const getProdi = () => api.get('/prodi')
export const getPeriode = () => api.get('/periode')