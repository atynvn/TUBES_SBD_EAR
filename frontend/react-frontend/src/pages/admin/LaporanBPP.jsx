import { useState } from 'react'
import { getLaporanAdmin } from '../../api/admin.js'
import useFetch from '../../hooks/useFetch.js'
import { bulan, rupiah } from '../../utils/format.js'
import PageHeader from '../../components/PageHeader.jsx'
import Pagination from '../../components/Pagination.jsx'
import StatusBadge from '../../components/StatusBadge.jsx'
import DataTable from '../../components/DataTable.jsx'
import Alert from '../../components/Alert.jsx'

// Halaman 11: Laporan BPP admin (pembayaran ditunda & gagal)
export default function LaporanBPP() {
  const [page, setPage] = useState(1)
  const { data, error, loading } = useFetch(() => getLaporanAdmin(page), [page])

  return (
    <>
      <PageHeader title="Laporan BPP" subtitle="Pembayaran ditunda dan gagal. Gunakan untuk mengingatkan mahasiswa." />
      <section className="card">
        <Alert>{error}</Alert>
        {data?.per_bulan?.length > 0 && (
          <div className="stat-grid">
            {data.per_bulan.map((b) => (
              <div className="stat" key={b.bulan}>
                <div className="stat-label">{bulan(b.bulan)}</div>
                <div className="stat-value">{rupiah(b.total)}</div>
                <div className="stat-label">{b.jumlah_pembayaran.toLocaleString('id-ID')} pembayaran</div>
              </div>
            ))}
          </div>
        )}
        <DataTable
          columns={[
            { key: 'mahasiswa', label: 'Mahasiswa' },
            { key: 'nim', label: 'NIM' },
            { key: 'bulan', label: 'Bulan', render: (b) => bulan(b.bulan) },
            { key: 'total', label: 'Total', render: (b) => rupiah(b.total) },
            { key: 'status', label: 'Status', render: (b) => <StatusBadge status={b.status} /> },
          ]}
          rows={data?.daftar.data || []}
          rowKey={(b) => b.id_bayar}
          loading={loading}
        />
        <Pagination page={page} totalPages={data?.daftar.total_pages} onChange={setPage} />
      </section>
    </>
  )
}