import { Navigate, Route, Routes } from 'react-router-dom'
import { useAuth } from './context/AuthContext.jsx'
import { HOME } from './components/menu.js'
import Layout from './components/Layout.jsx'
import ProtectedRoute from './components/ProtectedRoute.jsx'
import Login from './pages/Login.jsx'

import IsiKRS from './pages/mahasiswa/IsiKRS.jsx'
import PembayaranBPP from './pages/mahasiswa/PembayaranBPP.jsx'
import LaporanBPPMahasiswa from './pages/mahasiswa/LaporanBPP.jsx'

import PilihProdi from './pages/dosen/PilihProdi.jsx'
import PilihMataKuliah from './pages/dosen/PilihMataKuliah.jsx'
import TopIPK from './pages/dosen/TopIPK.jsx'

import PersetujuanKRS from './pages/admin/PersetujuanKRS.jsx'
import StatusPembayaran from './pages/admin/StatusPembayaran.jsx'
import KelolaAkun from './pages/admin/KelolaAkun.jsx'
import LaporanBPPAdmin from './pages/admin/LaporanBPP.jsx'

// Daftar URL halaman. Nomor halaman mengikuti Design UI (Tubes SBD.pdf).
export default function App() {
  const { user } = useAuth()

  return (
    <Routes>
      {/* Halaman 1 */}
      <Route path="/login" element={user ? <Navigate to={HOME[user.role]} replace /> : <Login />} />

      {/* Halaman 2-4: mahasiswa */}
      <Route element={<ProtectedRoute role="mahasiswa" />}>
        <Route path="/mahasiswa" element={<Layout />}>
          <Route path="krs" element={<IsiKRS />} />
          <Route path="pembayaran" element={<PembayaranBPP />} />
          <Route path="laporan" element={<LaporanBPPMahasiswa />} />
        </Route>
      </Route>

      {/* Halaman 5-7: dosen */}
      <Route element={<ProtectedRoute role="dosen" />}>
        <Route path="/dosen" element={<Layout />}>
          <Route path="prodi" element={<PilihProdi />} />
          <Route path="matakuliah" element={<PilihMataKuliah />} />
          <Route path="top-ipk" element={<TopIPK />} />
        </Route>
      </Route>

      {/* Halaman 8-11: admin */}
      <Route element={<ProtectedRoute role="admin" />}>
        <Route path="/admin" element={<Layout />}>
          <Route path="krs" element={<PersetujuanKRS />} />
          <Route path="pembayaran" element={<StatusPembayaran />} />
          <Route path="akun" element={<KelolaAkun />} />
          <Route path="laporan" element={<LaporanBPPAdmin />} />
        </Route>
      </Route>

      <Route path="*" element={<Navigate to={user ? HOME[user.role] : '/login'} replace />} />
    </Routes>
  )
}