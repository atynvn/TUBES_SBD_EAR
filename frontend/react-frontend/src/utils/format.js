const BULAN = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des']

// 4000000 -> "Rp 4.000.000"
export const rupiah = (n) => 'Rp ' + Math.round(Number(n) || 0).toLocaleString('id-ID')

// "2026-10-15T..." -> "15 Okt 2026"
export function tanggal(s) {
  if (!s) return '-'
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return s
  return `${d.getDate()} ${BULAN[d.getMonth()]} ${d.getFullYear()}`
}

// "2026-10" -> "Okt 2026"
export function bulan(s) {
  if (!s) return '-'
  const [y, m] = s.split('-')
  return `${BULAN[Number(m) - 1]} ${y}`
}

// {tahun_akademik: "2026/2027", semester: "ganjil"} -> "2026/2027 ganjil"
export const namaPeriode = (p) => (p ? `${p.tahun_akademik} ${p.semester}` : '')