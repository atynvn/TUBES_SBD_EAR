import { useState } from 'react'
import { getProdiDosen, lepasProdi, pilihProdi } from '../../api/dosen.js'
import useFetch from '../../hooks/useFetch.js'
import PageHeader from '../../components/PageHeader.jsx'
import Alert from '../../components/Alert.jsx'

// Halaman 5: Pilih Prodi (klik chip untuk menandai / melepas)
export default function PilihProdi() {
  const { data, error, loading, reload } = useFetch(getProdiDosen, [])
  const [sibuk, setSibuk] = useState(null)
  const [gagal, setGagal] = useState('')

  async function toggle(p) {
    setSibuk(p.id_prodi)
    setGagal('')
    try {
      if (p.dipilih) await lepasProdi(p.id_prodi)
      else await pilihProdi(p.id_prodi)
      reload()
    } catch (err) {
      setGagal(err.message)
    } finally {
      setSibuk(null)
    }
  }

  return (
    <>
      <PageHeader title="Pilih Prodi" subtitle="Tandai prodi tempat Anda mengajar." />
      <section className="card">
        <Alert>{error || gagal}</Alert>
        {loading && !data && <p className="muted">Memuat...</p>}
        <div className="chips">
          {(data || []).map((p) => (
            <button
              key={p.id_prodi}
              type="button"
              className={`chip ${p.dipilih ? 'chip-active' : ''}`}
              aria-pressed={p.dipilih}
              disabled={sibuk === p.id_prodi}
              onClick={() => toggle(p)}
            >
              {p.nama_prodi}
            </button>
          ))}
        </div>
      </section>
    </>
  )
}