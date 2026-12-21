// "Halaman 1 dari 3  [Sebelumnya] [Berikutnya]"
export default function Pagination({ page, totalPages, onChange }) {
  if (!totalPages || totalPages < 1) return null
  return (
    <div className="pagination">
      <span>
        Halaman {page.toLocaleString('id-ID')} dari {totalPages.toLocaleString('id-ID')}
      </span>
      <button type="button" className="btn btn-outline btn-sm" disabled={page <= 1} onClick={() => onChange(page - 1)}>
        Sebelumnya
      </button>
      <button
        type="button"
        className="btn btn-outline btn-sm"
        disabled={page >= totalPages}
        onClick={() => onChange(page + 1)}
      >
        Berikutnya
      </button>
    </div>
  )
}