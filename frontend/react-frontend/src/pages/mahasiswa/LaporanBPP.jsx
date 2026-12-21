import { getLaporanBpp } from '../../api/mahasiswa.js'
import useFetch from '../../hooks/useFetch.js'
import { rupiah, tanggal } from '../../utils/format.js'
import PageHeader from '../../components/PageHeader.jsx'
import DataTable from '../../components/DataTable.jsx'
import Alert from '../../components/Alert.jsx'

// Halaman 4: Laporan BPP mahasiswa (hanya yang lunas)
export default function LaporanBPP() {
  const { data, error, loading } = useFetch(getLaporanBpp, [])

  return (
    <>
      <PageHeader title="Laporan BPP" subtitle="Hanya pembayaran yang sudah lunas." />
      <section className="card">
        <Alert>{error}</Alert>
        <DataTable
          columns={[
            { key: 'tanggal', label: 'Tanggal bayar', render: (b) => tanggal(b.tanggal) },
            { key: 'total', label: 'Total', render: (b) => rupiah(b.total) },
          ]}
          rows={data?.data || []}
          rowKey={(b) => b.id_bayar}
          loading={loading}
        />
        <p className="total">Total lunas: {rupiah(data?.total_lunas)}</p>
      </section>
    </>
  )
}