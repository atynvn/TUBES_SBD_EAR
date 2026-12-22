import { useState } from 'react'
import { buatAkun, editAkun, getAkun, hapusAkun } from '../../api/admin.js'
import useFetch from '../../hooks/useFetch.js'
import PageHeader from '../../components/PageHeader.jsx'
import Pagination from '../../components/Pagination.jsx'
import DataTable from '../../components/DataTable.jsx'
import Alert from '../../components/Alert.jsx'

// Label "nomor induk" sesuai role: menghubungkan akun ke data mahasiswa/dosen/admin
const NOMOR_INDUK = { mahasiswa: 'NIM', dosen: 'NID', admin: 'Kode admin' }
const FORM_AWAL = { username: '', role: 'mahasiswa', nomor_induk: '' }

// Halaman 10: Kelola Akun (CRUD tabel users)
export default function KelolaAkun() {
  const [form, setForm] = useState(FORM_AWAL)
  const [page, setPage] = useState(1)
  const [sibuk, setSibuk] = useState(false)
  const [pesan, setPesan] = useState({ type: '', text: '' })
  const [edit, setEdit] = useState(null) // { id_user, username, reset_password }

  const { data, error, loading, reload } = useFetch(() => getAkun({ page }), [page])

  const ubahForm = (e) => setForm({ ...form, [e.target.name]: e.target.value })

  async function simpan(e) {
    e.preventDefault()
    setSibuk(true)
    setPesan({ type: '', text: '' })
    try {
      const res = await buatAkun({ ...form, username: form.username.trim(), nomor_induk: form.nomor_induk.trim() })
      setPesan({ type: 'sukses', text: `${form.username}: ${res.pesan}` })
      setForm(FORM_AWAL)
      setPage(1)
      reload()
    } catch (err) {
      setPesan({ type: 'error', text: err.message })
    } finally {
      setSibuk(false)
    }
  }

  async function simpanEdit() {
    setPesan({ type: '', text: '' })
    try {
      const res = await editAkun(edit.id_user, {
        username: edit.username.trim(),
        reset_password: edit.reset_password,
      })
      setPesan({ type: 'sukses', text: res.pesan })
      setEdit(null)
      reload()
    } catch (err) {
      setPesan({ type: 'error', text: err.message })
    }
  }

  async function hapus(a) {
    if (!window.confirm(`Hapus akun ${a.username}?`)) return
    setPesan({ type: '', text: '' })
    try {
      const res = await hapusAkun(a.id_user)
      setPesan({ type: 'sukses', text: res.pesan })
      reload()
    } catch (err) {
      setPesan({ type: 'error', text: err.message })
    }
  }

  return (
    <>
      <PageHeader
        title="Kelola Akun"
        subtitle="Buat username dan role. Password dikosongkan; pengguna membuatnya sendiri saat pertama masuk."
      />
      <Alert type={pesan.type} onClose={() => setPesan({ type: '', text: '' })}>
        {pesan.text}
      </Alert>

      <section className="card">
        <form onSubmit={simpan}>
          <div className="form-grid cols-3">
            <label className="field">
              <span>Username</span>
              <input
                className="input"
                name="username"
                placeholder="mis. andi.mhs"
                pattern="[a-z0-9._]{3,50}"
                title="3-50 karakter: huruf kecil, angka, titik, atau garis bawah"
                value={form.username}
                onChange={ubahForm}
                required
              />
            </label>
            <label className="field">
              <span>Role</span>
              <select className="input select" name="role" value={form.role} onChange={ubahForm}>
                <option value="mahasiswa">mahasiswa</option>
                <option value="dosen">dosen</option>
                <option value="admin">admin</option>
              </select>
            </label>
            <label className="field">
              <span>{NOMOR_INDUK[form.role]}</span>
              <input
                className="input"
                name="nomor_induk"
                placeholder={`${NOMOR_INDUK[form.role]} pemilik akun`}
                value={form.nomor_induk}
                onChange={ubahForm}
                required
              />
            </label>
          </div>
          <button className="btn btn-primary" disabled={sibuk}>
            {sibuk ? 'Menyimpan...' : 'Buat akun'}
          </button>
        </form>
      </section>

      <section className="card">
        <Alert>{error}</Alert>
        <DataTable
          columns={[
            {
              key: 'username',
              label: 'Username',
              render: (a) =>
                edit?.id_user === a.id_user ? (
                  <input
                    className="input input-inline"
                    value={edit.username}
                    onChange={(e) => setEdit({ ...edit, username: e.target.value })}
                    autoFocus
                  />
                ) : (
                  a.username
                ),
            },
            { key: 'role', label: 'Role' },
            {
              key: 'password',
              label: 'Password',
              render: (a) =>
                edit?.id_user === a.id_user ? (
                  <label className="check">
                    <input
                      type="checkbox"
                      checked={edit.reset_password}
                      onChange={(e) => setEdit({ ...edit, reset_password: e.target.checked })}
                    />
                    Kosongkan password
                  </label>
                ) : (
                  a.password
                ),
            },
            {
              key: 'aksi',
              label: 'Aksi',
              render: (a) =>
                edit?.id_user === a.id_user ? (
                  <div className="actions">
                    <button className="btn btn-primary btn-sm" onClick={simpanEdit}>
                      Simpan
                    </button>
                    <button className="btn btn-outline btn-sm" onClick={() => setEdit(null)}>
                      Batal
                    </button>
                  </div>
                ) : (
                  <div className="actions">
                    <button
                      className="btn btn-outline btn-sm"
                      onClick={() => setEdit({ id_user: a.id_user, username: a.username, reset_password: false })}
                    >
                      Edit
                    </button>
                    <button className="btn btn-outline btn-sm" onClick={() => hapus(a)}>
                      Hapus
                    </button>
                  </div>
                ),
            },
          ]}
          rows={data?.data || []}
          rowKey={(a) => a.id_user}
          loading={loading}
        />
        <Pagination page={page} totalPages={data?.total_pages} onChange={setPage} />
      </section>
    </>
  )
}