// Menu sidebar per role (urutan mengikuti Design UI).
export const MENU = {
  mahasiswa: {
    label: 'Mahasiswa',
    items: [
      { to: '/mahasiswa/pembayaran', label: 'Pembayaran BPP' },
      { to: '/mahasiswa/laporan', label: 'Laporan BPP' },
      { to: '/mahasiswa/krs', label: 'Isi KRS' },
    ],
  },
  dosen: {
    label: 'Dosen',
    items: [
      { to: '/dosen/prodi', label: 'Pilih Prodi' },
      { to: '/dosen/matakuliah', label: 'Pilih Mata Kuliah' },
      { to: '/dosen/top-ipk', label: 'Top 10 IPK' },
    ],
  },
  admin: {
    label: 'Admin',
    items: [
      { to: '/admin/krs', label: 'Persetujuan KRS' },
      { to: '/admin/pembayaran', label: 'Status Pembayaran' },
      { to: '/admin/akun', label: 'Kelola Akun' },
      { to: '/admin/laporan', label: 'Laporan BPP' },
    ],
  },
}

// Halaman pertama setelah login untuk tiap role
export const HOME = {
  mahasiswa: '/mahasiswa/krs',
  dosen: '/dosen/prodi',
  admin: '/admin/krs',
}