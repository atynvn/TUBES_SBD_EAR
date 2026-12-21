import { useCallback, useEffect, useState } from 'react'

// Memanggil fungsi API dan menyimpan hasilnya.
// fn dipanggil ulang setiap kali isi deps berubah, atau saat reload() dipanggil.
export default function useFetch(fn, deps = []) {
  const [versi, setVersi] = useState(0)
  const [hasil, setHasil] = useState({ key: null, data: null, error: '' })
  const key = JSON.stringify([...deps, versi])

  useEffect(() => {
    let batal = false
    fn()
      .then((data) => !batal && setHasil({ key, data, error: '' }))
      .catch((e) => !batal && setHasil((h) => ({ key, data: h.data, error: e.message })))
    return () => {
      batal = true
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key])

  const reload = useCallback(() => setVersi((v) => v + 1), [])
  // Data lama tetap ditampilkan selama data baru dimuat (tabel tidak berkedip)
  return { data: hasil.data, error: hasil.error, loading: hasil.key !== key, reload }
}