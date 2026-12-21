import { useState } from 'react'
import { getTopIpk } from '../../api/dosen.js'
import { getProdi } from '../../api/auth.js'
import useFetch from '../../hooks/useFetch.js'
import PageHeader from '../../components/PageHeader.jsx'
import DataTable from '../../components/DataTable.jsx'
import Alert from '../../components/Alert.jsx'

const kosong = () => Promise.resolve(null)

// Halaman 7: Top 10 IPK per prodi
export default function TopIPK() {
  const [prodi, setProdi] = useState('')
  const prodiList = useFetch(getProdi, [])
  const top = useFetch(() => (prodi ? getTopIpk(prodi) : kosong()), [prodi])

  return (
    <>
      <PageHeader title="Top 10 IPK" subtitle="Pilih prodi untuk melihat 10 mahasiswa dengan IPK tertinggi." />
      <section className="card">
        <div className="toolbar">
          <select className="input select" value={prodi} onChange={(e) => setProdi(e.target.value)}>
            <option value="">Pilih prodi</option>
            {(prodiList.data || []).map((p) => (
              <option key={p.id_prodi} value={p.id_prodi}>
                {p.nama_prodi}
              </option>
            ))}
          </select>
        </div>
        <Alert>{top.error}</Alert>
        {!prodi ? (
          <p className="muted">Pilih prodi dulu untuk menampilkan daftar.</p>
        ) : (
          <DataTable
            columns={[
              { key: 'peringkat', label: 'Peringkat', width: 90 },
              { key: 'nama', label: 'Nama' },
              { key: 'nim', label: 'NIM' },
              { key: 'ipk', label: 'IPK', render: (m) => Number(m.ipk).toFixed(2) },
            ]}
            rows={top.data || []}
            rowKey={(m) => m.nim}
            loading={top.loading}
          />
        )}
      </section>
    </>
  )
}