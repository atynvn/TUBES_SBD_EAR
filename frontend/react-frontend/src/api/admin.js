import { api } from './client.js'

// Halaman 8: Persetujuan KRS
export const getKrsAdmin = ({ q, status, page }) => api.get('/admin/krs', { q, status, page })
export const putuskanKrs = (id, status) => api.patch(`/admin/krs/${id}`, { status })

// Halaman 9: Status Pembayaran
export const getPembayaran = ({ q, status, page }) => api.get('/admin/pembayaran', { q, status, page })
export const ubahStatusBayar = (id, status) => api.patch(`/admin/pembayaran/${id}`, { status })

// Halaman 10: Kelola Akun
export const getAkun = ({ q, page }) => api.get('/admin/akun', { q, page })
export const buatAkun = (body) => api.post('/admin/akun', body)
export const editAkun = (id, body) => api.put(`/admin/akun/${id}`, body)
export const hapusAkun = (id) => api.del(`/admin/akun/${id}`)

// Halaman 11: Laporan BPP
export const getLaporanAdmin = (page) => api.get('/admin/laporan-bpp', { page })