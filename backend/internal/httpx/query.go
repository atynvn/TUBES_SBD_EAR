package httpx

import (
	"math"
	"net/http"
	"strconv"
	"strings"
)

// Pager untuk paginasi: ?page=1&size=8 (size maksimal 50). Tidak pernah memuat semua baris.
type Pager struct{ Page, Size int }

func (p Pager) Offset() int { return (p.Page - 1) * p.Size }

func GetPager(r *http.Request, defSize int) Pager {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 50 {
		size = defSize
	}
	return Pager{page, size}
}

// PageResult adalah bentuk jawaban semua daftar berhalaman.
type PageResult struct {
	Data       any `json:"data"`
	Page       int `json:"page"`
	Size       int `json:"size"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

func NewPage(data any, p Pager, total int) PageResult {
	return PageResult{data, p.Page, p.Size, total, int(math.Ceil(float64(total) / float64(p.Size)))}
}

// PathID membaca {name} di URL sebagai angka positif.
func PathID(r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	return id, err == nil && id > 0
}

// LikeEscape menghindari karakter wildcard dari input pengguna di LIKE.
func LikeEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// Where menyusun klausa WHERE dengan placeholder ? (prepared statement).
type Where struct {
	parts []string
	Args  []any
}

func (b *Where) Add(cond string, args ...any) {
	b.parts = append(b.parts, cond)
	b.Args = append(b.Args, args...)
}

func (b *Where) SQL() string {
	if len(b.parts) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(b.parts, " AND ")
}
