import { api } from './client.js'

// Halaman 2: Isi KRS
export const getKelas = ({ q, prodi, page }) => api.get('/mahasiswa/kelas', { q, prodi, page })
export const getKrsSaya = () => api.get('/mahasiswa/krs')
export const kirimKrs = (idKelas) => api.post('/mahasiswa/krs', { kelas: idKelas })

// Halaman 3: Pembayaran BPP
export const getTagihan = (periode) => api.get('/mahasiswa/tagihan', { periode })
export const bayarBpp = (body) => api.post('/mahasiswa/pembayaran', body)
export const getRiwayatBayar = () => api.get('/mahasiswa/pembayaran')
export const batalBayar = (id) => api.del(`/mahasiswa/pembayaran/${id}`)

// Halaman 4: Laporan BPP
export const getLaporanBpp = () => api.get('/mahasiswa/laporan-bpp')