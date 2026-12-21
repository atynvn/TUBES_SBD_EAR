import { useState } from 'react'
import { getKrsAdmin, putuskanKrs } from '../../api/admin.js'
import useFetch from '../../hooks/useFetch.js'
import useDebounce from '../../hooks/useDebounce.js'
import PageHeader from '../../components/PageHeader.jsx'
import Pagination from '../../components/Pagination.jsx'
import StatusBadge from '../../components/StatusBadge.jsx'
import DataTable from '../../components/DataTable.jsx'
import Alert from '../../components/Alert.jsx'

// Halaman 8: Persetujuan KRS (search + filter + paginasi di tabel 1 juta baris)
export default function PersetujuanKRS() {
  const [q, setQ] = useState('')
  const [status, setStatus] = useState('')
  const [page, setPage] = useState(1)
  const [sibuk, setSibuk] = useState(null)
  const [pesan, setPesan] = useState({ type: '', text: '' })
  const qDebounced = useDebounce(q)

  const { data, error, loading, reload } = useFetch(
    () => getKrsAdmin({ q: qDebounced, status, page }),
    [qDebounced, status, page],
  )

  async function putuskan(d, keputusan) {
    setSibuk(d.id_detail)
    setPesan({ type: '', text: '' })
    try {
      await putuskanKrs(d.id_detail, keputusan)
      setPesan({ type: 'sukses', text: `${d.mahasiswa} - ${d.mata_kuliah}: ${keputusan}.` })
      reload()
    } catch (err) {
      setPesan({ type: 'error', text: err.message })
    } finally {
      setSibuk(null)
    }
  }

  const columns = [
    { key: 'mahasiswa', label: 'Mahasiswa' },
    { key: 'nim', label: 'NIM' },
    { key: 'mata_kuliah', label: 'Mata kuliah' },
    { key: 'status', label: 'Status', render: (d) => <StatusBadge status={d.status} /> },
    {
      key: 'aksi',
      label: 'Aksi',
      render: (d) =>
        d.status === 'menunggu' && (
          <div className="actions">
            <button className="btn btn-success btn-sm" disabled={sibuk === d.id_detail} onClick={() => putuskan(d, 'disetujui')}>
              Setujui
            </button>
            <button className="btn btn-outline btn-sm" disabled={sibuk === d.id_detail} onClick={() => putuskan(d, 'ditolak')}>
              Tolak
            </button>
          </div>
        ),
    },
  ]

  return (
    <>
      <PageHeader title="Persetujuan KRS" subtitle="Setujui atau tolak kelas yang diajukan mahasiswa." />
      <Alert type={pesan.type} onClose={() => setPesan({ type: '', text: '' })}>
        {pesan.text}
      </Alert>
      <section className="card">
        <div className="toolbar">
          <input
            className="input"
            placeholder="Cari nama, NIM, atau mata kuliah"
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
            <option value="menunggu">menunggu</option>
            <option value="disetujui">disetujui</option>
            <option value="ditolak">ditolak</option>
          </select>
        </div>
        <Alert>{error}</Alert>
        <DataTable columns={columns} rows={data?.data || []} rowKey={(d) => d.id_detail} loading={loading} />
        <Pagination page={page} totalPages={data?.total_pages} onChange={setPage} />
      </section>
    </>
  )
}