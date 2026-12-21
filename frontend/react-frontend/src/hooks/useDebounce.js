import { useEffect, useState } from 'react'

// Menunda perubahan nilai (mis. teks pencarian) supaya API tidak dipanggil di setiap ketukan.
export default function useDebounce(value, delay = 400) {
  const [v, setV] = useState(value)
  useEffect(() => {
    const t = setTimeout(() => setV(value), delay)
    return () => clearTimeout(t)
  }, [value, delay])
  return v
}