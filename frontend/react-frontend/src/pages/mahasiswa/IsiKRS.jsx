import { useState } from 'react'
import { getKelas, getKrsSaya, kirimKrs } from '../../api/mahasiswa.js'
import { getProdi } from '../../api/auth.js'
import useFetch from '../../hooks/useFetch.js'
import useDebounce from '../../hooks/useDebounce.js'
import { namaPeriode } from '../../utils/format.js'
import PageHeader from '../../components/PageHeader.jsx'
import Pagination from '../../components/Pagination.jsx'
import StatusBadge from '../../components/StatusBadge.jsx'
import DataTable from '../../components/DataTable.jsx'
import Alert from '../../components/Alert.jsx'

// Halaman 2: Isi KRS
export default function IsiKRS() {
  const [q, setQ] = useState('')
  const [prodi, setProdi] = useState('')
  const [page, setPage] = useState(1)
  const [dipilih, setDipilih] = useState({}) // { id_pengampu: kelas }
  const [pesan, setPesan] = useState({ type: '', text: '' })
  const [mengirim, setMengirim] = useState(false)
  const qDebounced = useDebounce(q)

  const prodiList = useFetch(getProdi, [])
  const kelas = useFetch(() => getKelas({ q: qDebounced, prodi, page }), [qDebounced, prodi, page])
  const krs = useFetch(getKrsSaya, [])

  const periode = kelas.data?.periode || krs.data?.periode
  const rows = kelas.data?.kelas.data || []
  const detailKrs = krs.data?.detail || []
  // Mata kuliah yang sudah ada di KRS (dan tidak ditolak) tidak bisa diambil lagi
  const sudahDiambil = new Set(detailKrs.filter((d) => d.status_persetujuan !== 'ditolak').map((d) => d.mata_kuliah))

  const listDipilih = Object.values(dipilih)
  const totalSks = listDipilih.reduce((s, k) => s + k.sks, 0)

  function toggle(k) {
    setDipilih((prev) => {
      const next = { ...prev }
      if (next[k.id_pengampu]) delete next[k.id_pengampu]
      else next[k.id_pengampu] = k
      return next
    })
  }

  async function kirim() {
    setMengirim(true)
    setPesan({ type: '', text: '' })
    try {
      const res = await kirimKrs(listDipilih.map((k) => k.id_pengampu))
      setPesan({ type: 'sukses', text: `${res.pesan} (${res.jumlah_kelas} kelas, ${res.total_sks} SKS).` })
      setDipilih({})
      krs.reload()
      kelas.reload()
    } catch (err) {
      setPesan({ type: 'error', text: err.message })
    } finally {
      setMengirim(false)
    }
  }

  const columns = [
    {
      key: 'pilih',
      label: '',
      width: 36,
      render: (k) => {
        const penuh = k.sisa_kuota <= 0
        const dobel = sudahDiambil.has(k.mata_kuliah)
        // Satu mata kuliah hanya boleh satu kelas
        const kembar = listDipilih.some((x) => x.mata_kuliah === k.mata_kuliah && x.id_pengampu !== k.id_pengampu)
        return (
          <input
            type="checkbox"
            checked={!!dipilih[k.id_pengampu]}
            disabled={(penuh || dobel || kembar) && !dipilih[k.id_pengampu]}
            title={
              penuh ? 'Kuota penuh' : dobel ? 'Mata kuliah sudah ada di KRS' : kembar ? 'Kelas lain mata kuliah ini sudah dipilih' : ''
            }
            onChange={() => toggle(k)}
          />
        )
      },
    },
    { key: 'kode_kelas', label: 'Kode kelas' },
    { key: 'mata_kuliah', label: 'Mata kuliah' },
    { key: 'sks', label: 'SKS' },
    { key: 'dosen', label: 'Dosen' },
    { key: 'sisa_kuota', label: 'Sisa kuota', render: (k) => Math.max(0, k.sisa_kuota) },
  ]

  return (
    <>
      <PageHeader
        title="Isi KRS"
        subtitle={`Periode ${namaPeriode(periode)}. Pilih kelas, kirim KRS, lalu tunggu persetujuan admin.`}
      />
      <Alert type={pesan.type} onClose={() => setPesan({ type: '', text: '' })}>
        {pesan.text}
      </Alert>

      <section className="card">
        <div className="toolbar">
          <input
            className="input"
            placeholder="Cari mata kuliah, kode kelas, atau dosen"
            value={q}
            onChange={(e) => {
              setQ(e.target.value)
              setPage(1)
            }}
          />
          <select
            className="input select"
            value={prodi}
            onChange={(e) => {
              setProdi(e.target.value)
              setPage(1)
            }}
          >
            <option value="">Semua prodi</option>
            {(prodiList.data || []).map((p) => (
              <option key={p.id_prodi} value={p.id_prodi}>
                {p.nama_prodi}
              </option>
            ))}
          </select>
        </div>
        <Alert>{kelas.error}</Alert>
        <DataTable columns={columns} rows={rows} rowKey={(k) => k.id_pengampu} loading={kelas.loading} />
        <Pagination page={page} totalPages={kelas.data?.kelas.total_pages} onChange={setPage} />
        <div className="card-footer">
          <span>
            {listDipilih.length} kelas dipilih, {totalSks} SKS
          </span>
          <button className="btn btn-primary" disabled={listDipilih.length === 0 || mengirim} onClick={kirim}>
            {mengirim ? 'Mengirim...' : 'Kirim KRS'}
          </button>
        </div>
      </section>

      <section className="card">
        <h2 className="card-title">KRS saya</h2>
        <Alert>{krs.error}</Alert>
        <DataTable
          columns={[
            { key: 'kode_kelas', label: 'Kode kelas' },
            { key: 'mata_kuliah', label: 'Mata kuliah' },
            { key: 'sks', label: 'SKS' },
            {
              key: 'status_persetujuan',
              label: 'Status persetujuan',
              render: (d) => <StatusBadge status={d.status_persetujuan} />,
            },
          ]}
          rows={detailKrs}
          rowKey={(d) => d.id_detail}
          loading={krs.loading}
          empty="Belum ada kelas di KRS periode ini."
        />
      </section>
    </>
  )
}