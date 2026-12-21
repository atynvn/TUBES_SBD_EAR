// Label status berwarna: kuning (menunggu/ditunda), hijau (disetujui/lunas), merah (ditolak/gagal).
const WARNA = {
  menunggu: 'kuning',
  ditunda: 'kuning',
  disetujui: 'hijau',
  lunas: 'hijau',
  ditolak: 'merah',
  gagal: 'merah',
}

export default function StatusBadge({ status }) {
  return <span className={`badge badge-${WARNA[status] || 'abu'}`}>{status}</span>
}