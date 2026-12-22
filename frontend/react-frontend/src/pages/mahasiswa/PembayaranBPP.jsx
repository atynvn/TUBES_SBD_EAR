import { useState } from 'react'
import { batalBayar, bayarBpp, getRiwayatBayar, getTagihan } from '../../api/mahasiswa.js'
import { getPeriode } from '../../api/auth.js'
import useFetch from '../../hooks/useFetch.js'
import { namaPeriode, rupiah, tanggal } from '../../utils/format.js'
import PageHeader from '../../components/PageHeader.jsx'
import StatusBadge from '../../components/StatusBadge.jsx'
import DataTable from '../../components/DataTable.jsx'
import Alert from '../../components/Alert.jsx'

// Metode hanya ditampilkan; ERD belum punya kolom untuk menyimpannya.
const METODE = ['Transfer bank', 'Virtual account', 'Teller bank']

// Halaman 3: Pembayaran BPP
export default function PembayaranBPP() {
  const [periode, setPeriode] = useState('')
  const [metode, setMetode] = useState(METODE[0])
  const [pesan, setPesan] = useState({ type: '', text: '' })
  const [mengirim, setMengirim] = useState(false)

  const periodeList = useFetch(getPeriode, [])
  // Selama belum dipilih, dropdown menunjuk periode aktif
  const aktif = periodeList.data?.find((p) => p.status_periode === 'aktif')
  const idPeriode = periode || (aktif ? String(aktif.id_periode) : '')

  const tagihan = useFetch(() => getTagihan(idPeriode), [idPeriode])
  const riwayat = useFetch(getRiwayatBayar, [])

  const sisa = tagihan.data?.sisa_tagihan ?? 0

  async function bayar() {
    setMengirim(true)
    setPesan({ type: '', text: '' })
    try {
      const res = await bayarBpp({ id_periode: Number(idPeriode), total_harga: sisa, metode })
      setPesan({ type: 'sukses', text: res.pesan })
      tagihan.reload()
      riwayat.reload()
    } catch (err) {
      setPesan({ type: 'error', text: err.message })
    } finally {
      setMengirim(false)
    }
  }

  // Membatalkan pembayaran sendiri yang masih "ditunda"
  async function batal(b) {
    if (!window.confirm(`Batalkan pembayaran ${rupiah(b.total)}?`)) return
    setPesan({ type: '', text: '' })
    try {
      const res = await batalBayar(b.id_bayar)
      setPesan({ type: 'sukses', text: res.pesan })
      tagihan.reload()
      riwayat.reload()
    } catch (err) {
      setPesan({ type: 'error', text: err.message })
    }
  }

  return (
    <>
      <PageHeader
        title="Pembayaran BPP"
        subtitle="Bayar BPP periode berjalan. Admin akan memverifikasi status pembayaran Anda."
      />
      <Alert type={pesan.type} onClose={() => setPesan({ type: '', text: '' })}>
        {pesan.text}
      </Alert>

      <section className="card">
        <div className="form-grid cols-3">
          <label className="field">
            <span>Periode</span>
            <select className="input select" value={idPeriode} onChange={(e) => setPeriode(e.target.value)}>
              {(periodeList.data || []).map((p) => (
                <option key={p.id_periode} value={p.id_periode}>
                  {namaPeriode(p)}
                </option>
              ))}
            </select>
          </label>
          <label className="field">
            <span>Total BPP</span>
            <input className="input" readOnly value={tagihan.loading ? 'Memuat...' : rupiah(sisa)} />
          </label>
          <label className="field">
            <span>Metode</span>
            <select className="input select" value={metode} onChange={(e) => setMetode(e.target.value)}>
              {METODE.map((m) => (
                <option key={m}>{m}</option>
              ))}
            </select>
          </label>
        </div>
        <Alert>{tagihan.error}</Alert>
        <button className="btn btn-primary" disabled={mengirim || sisa <= 0 || !idPeriode} onClick={bayar}>
          {mengirim ? 'Memproses...' : 'Bayar BPP'}
        </button>
      </section>

      <section className="card">
        <h2 className="card-title">Riwayat pembayaran</h2>
        <Alert>{riwayat.error}</Alert>
        <DataTable
          columns={[
            { key: 'tanggal', label: 'Tanggal', render: (b) => tanggal(b.tanggal) },
            { key: 'total', label: 'Total', render: (b) => rupiah(b.total) },
            { key: 'status', label: 'Status', render: (b) => <StatusBadge status={b.status} /> },
            {
              key: 'aksi',
              label: '',
              render: (b) =>
                b.status === 'ditunda' && (
                  <button className="btn btn-outline btn-sm" onClick={() => batal(b)}>
                    Batalkan
                  </button>
                ),
            },
          ]}
          rows={riwayat.data || []}
          rowKey={(b) => b.id_bayar}
          loading={riwayat.loading}
          empty="Belum ada pembayaran."
        />
      </section>
    </>
  )
}