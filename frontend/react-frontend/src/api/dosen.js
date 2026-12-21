import { api } from './client.js'

// Halaman 5: Pilih Prodi
export const getProdiDosen = () => api.get('/dosen/prodi')
export const pilihProdi = (id) => api.put(`/dosen/prodi/${id}`)
export const lepasProdi = (id) => api.del(`/dosen/prodi/${id}`)

// Halaman 6: Pilih Mata Kuliah
export const getKelasDosen = (page) => api.get('/dosen/kelas', { page })
export const ampuKelas = (id) => api.post(`/dosen/kelas/${id}/ampu`)
export const lepasKelas = (id) => api.post(`/dosen/kelas/${id}/lepas`)

// Halaman 7: Top 10 IPK
export const getTopIpk = (prodi) => api.get('/dosen/top-ipk', { prodi })