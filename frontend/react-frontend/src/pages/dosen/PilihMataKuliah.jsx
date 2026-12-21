import { useState } from 'react'
import { Link } from 'react-router-dom'
import { ampuKelas, getKelasDosen, lepasKelas } from '../../api/dosen.js'
import useFetch from '../../hooks/useFetch.js'
import PageHeader from '../../components/PageHeader.jsx'
import Pagination from '../../components/Pagination.jsx'
import DataTable from '../../components/DataTable.jsx'
import Alert from '../../components/Alert.jsx'

// Halaman 6: Pilih Mata Kuliah (Ampu / Lepas kelas)
export default function PilihMataKuliah() {
  const [page, setPage] = useState(1)
  const [pesan, setPesan] = useState({ type: '', text: '' })
  const [sibuk, setSibuk] = useState(null)
  const { data, error, loading, reload } = useFetch(() => getKelasDosen(page), [page])

  const jumlahProdi = data?.jumlah_prodi ?? 0

  async function aksi(k) {
    setSibuk(k.id_pengampu)
    setPesan({ type: '', text: '' })
    try {
      const res = k.aksi === 'lepas' ? await lepasKelas(k.id_pengampu) : await ampuKelas(k.id_pengampu)
      setPesan({ type: 'sukses', text: `${k.kode_kelas} ${k.mata_kuliah}: ${res.pesan}` })
      reload()
    } catch (err) {
      setPesan({ type: 'error', text: err.message })
    } finally {
      setSibuk(null)
    }
  }

  const columns = [
    { key: 'kode_kelas', label: 'Kode kelas' },
    { key: 'mata_kuliah', label: 'Mata kuliah' },
    { key: 'sks', label: 'SKS' },
    { key: 'prodi', label: 'Prodi' },
    { key: 'kuota', label: 'Kuota' },
    {
      key: 'aksi',
      label: 'Aksi',
      render: (k) => (
        <button
          className={`btn btn-sm ${k.aksi === 'lepas' ? 'btn-outline' : 'btn-primary'}`}
          disabled={sibuk === k.id_pengampu}
          onClick={() => aksi(k)}
        >
          {k.aksi === 'lepas' ? 'Lepas' : 'Ampu'}
        </button>
      ),
    },
  ]

  return (
    <>
      <PageHeader
        title="Pilih Mata Kuliah"
        subtitle={`Kelas yang tampil mengikuti prodi pilihan Anda (${jumlahProdi} prodi).`}
      />
      <Alert type={pesan.type} onClose={() => setPesan({ type: '', text: '' })}>
        {pesan.text}
      </Alert>
      <section className="card">
        <Alert>{error}</Alert>
        {data && jumlahProdi === 0 ? (
          <p className="muted">
            Anda belum memilih prodi. Pilih dulu di halaman <Link to="/dosen/prodi">Pilih Prodi</Link>.
          </p>
        ) : (
          <>
            <DataTable columns={columns} rows={data?.kelas.data || []} rowKey={(k) => k.id_pengampu} loading={loading} />
            <Pagination page={page} totalPages={data?.kelas.total_pages} onChange={setPage} />
          </>
        )}
      </section>
    </>
  )
}