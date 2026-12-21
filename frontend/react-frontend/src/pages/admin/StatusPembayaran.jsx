import { useState } from 'react'
import { getPembayaran, ubahStatusBayar } from '../../api/admin.js'
import useFetch from '../../hooks/useFetch.js'
import useDebounce from '../../hooks/useDebounce.js'
import { rupiah, tanggal } from '../../utils/format.js'
import PageHeader from '../../components/PageHeader.jsx'
import Pagination from '../../components/Pagination.jsx'
import StatusBadge from '../../components/StatusBadge.jsx'
import DataTable from '../../components/DataTable.jsx'
import Alert from '../../components/Alert.jsx'

const STATUS = ['ditunda', 'lunas', 'gagal']

// Halaman 9: Status Pembayaran
export default function StatusPembayaran() {
  const [q, setQ] = useState('')
  const [status, setStatus] = useState('')
  const [page, setPage] = useState(1)
  const [sibuk, setSibuk] = useState(null)
  const [pesan, setPesan] = useState({ type: '', text: '' })
  const qDebounced = useDebounce(q)

  const { data, error, loading, reload } = useFetch(
    () => getPembayaran({ q: qDebounced, status, page }),
    [qDebounced, status, page],
  )

  async function ubah(b, baru) {
    if (baru === b.status) return
    setSibuk(b.id_bayar)
    setPesan({ type: '', text: '' })
    try {
      await ubahStatusBayar(b.id_bayar, baru)
      setPesan({ type: 'sukses', text: `Pembayaran ${b.mahasiswa} menjadi ${baru}.` })
      reload()
    } catch (err) {
      setPesan({ type: 'error', text: err.message })
    } finally {
      setSibuk(null)
    }
  }

  const columns = [
    { key: 'mahasiswa', label: 'Mahasiswa' },
    { key: 'tanggal', label: 'Tanggal', render: (b) => tanggal(b.tanggal) },
    { key: 'total', label: 'Total', render: (b) => rupiah(b.total) },
    { key: 'status', label: 'Status', render: (b) => <StatusBadge status={b.status} /> },
    {
      key: 'ubah',
      label: 'Ubah status',
      render: (b) => (
        <select
          className="input select select-status"
          value={b.status}
          disabled={sibuk === b.id_bayar}
          onChange={(e) => ubah(b, e.target.value)}
        >
          {STATUS.map((s) => (
            <option key={s}>{s}</option>
          ))}
        </select>
      ),
    },
  ]

  return (
    <>
      <PageHeader title="Status Pembayaran" subtitle="Ubah status pembayaran BPP mahasiswa." />
      <Alert type={pesan.type} onClose={() => setPesan({ type: '', text: '' })}>
        {pesan.text}
      </Alert>
      <section className="card">
        <div className="toolbar">
          <input
            className="input"
            placeholder="Cari nama mahasiswa"
            value={q}
            onChange={(e) => {
              setQ(e.target.value)
              setPage(1)
            }}
          />
          <select
            className="input select"
            value={status}
            onChange={(e) => {
              setStatus(e.target.value)
              setPage(1)
            }}
          >
            <option value="">Semua status</option>
            {STATUS.map((s) => (
              <option key={s}>{s}</option>
            ))}
          </select>
        </div>
        <Alert>{error}</Alert>
        <DataTable columns={columns} rows={data?.data || []} rowKey={(b) => b.id_bayar} loading={loading} />
        <Pagination page={page} totalPages={data?.total_pages} onChange={setPage} />
      </section>
    </>
  )
}