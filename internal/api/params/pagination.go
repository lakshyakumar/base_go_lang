package params

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// PaginationConditions holds optional filter and pagination controls for list queries.
// All fields are pointers — nil means "not provided" and the default is applied.
type PaginationConditions struct {
	Limit         *int       `json:"limit"`
	Offset        *int       `json:"offset"`
	SortBy        *string    `json:"sortBy"`
	Order         *string    `json:"order"`         // "ASC" or "DESC"
	CreatedAfter  *time.Time `json:"createdAfter"`  // filter: created_at > value
	CreatedBefore *time.Time `json:"createdBefore"` // filter: created_at < value
	UpdatedAfter  *time.Time `json:"updatedAfter"`  // filter: updated_at > value
	UpdatedBefore *time.Time `json:"updatedBefore"` // filter: updated_at < value
}

// ResolvedLimit returns the effective page size applying defaults and clamping.
func (p PaginationConditions) ResolvedLimit() int {
	if p.Limit != nil && *p.Limit > 0 && *p.Limit <= 100 {
		return *p.Limit
	}
	return 20
}

// ResolvedOffset returns the effective row offset applying defaults.
func (p PaginationConditions) ResolvedOffset() int {
	if p.Offset != nil && *p.Offset >= 0 {
		return *p.Offset
	}
	return 0
}

// AppliedPagination is the resolved form of PaginationConditions ready for pgx queries.
type AppliedPagination struct {
	// WhereClauses are extra conditions to AND into the base WHERE clause.
	// Positional parameters start at $1.
	WhereClauses []string
	// FilterArgs are the argument values for WhereClauses.
	FilterArgs []any
	// SortBy is the validated, safe column name.
	SortBy string
	// Order is "ASC" or "DESC".
	Order string
	// Limit is the resolved page size.
	Limit int
	// Offset is the resolved row offset.
	Offset int
}

// WhereSQL injects the filter conditions into baseWhere with AND.
func (ap AppliedPagination) WhereSQL(baseWhere string) string {
	where := baseWhere
	for _, w := range ap.WhereClauses {
		where += " AND " + w
	}
	return where
}

// TailSQL returns the ORDER BY / LIMIT / OFFSET clause.
// baseArgIdx is the number of positional args already used in the query before
// the filter args (typically 0 for most list queries).
func (ap AppliedPagination) TailSQL(baseArgIdx int) (sql string, args []any) {
	limitIdx := baseArgIdx + len(ap.FilterArgs) + 1
	offsetIdx := limitIdx + 1
	sql = fmt.Sprintf("ORDER BY %s %s LIMIT $%d OFFSET $%d",
		ap.SortBy, ap.Order, limitIdx, offsetIdx)
	args = []any{ap.Limit, ap.Offset}
	return
}

// Apply resolves PaginationConditions into SQL fragments ready for a pgx query.
// allowedSortCols is the whitelist for the sortBy param; the first entry is the
// default sort column.
func (p PaginationConditions) Apply(allowedSortCols []string) AppliedPagination {
	ap := AppliedPagination{
		SortBy: allowedSortCols[0],
		Order:  "DESC",
		Limit:  p.ResolvedLimit(),
		Offset: p.ResolvedOffset(),
	}

	idx := 0

	if p.CreatedAfter != nil {
		idx++
		ap.WhereClauses = append(ap.WhereClauses, fmt.Sprintf("created_at > $%d", idx))
		ap.FilterArgs = append(ap.FilterArgs, *p.CreatedAfter)
	}
	if p.CreatedBefore != nil {
		idx++
		ap.WhereClauses = append(ap.WhereClauses, fmt.Sprintf("created_at < $%d", idx))
		ap.FilterArgs = append(ap.FilterArgs, *p.CreatedBefore)
	}
	if p.UpdatedAfter != nil {
		idx++
		ap.WhereClauses = append(ap.WhereClauses, fmt.Sprintf("updated_at > $%d", idx))
		ap.FilterArgs = append(ap.FilterArgs, *p.UpdatedAfter)
	}
	if p.UpdatedBefore != nil {
		idx++
		ap.WhereClauses = append(ap.WhereClauses, fmt.Sprintf("updated_at < $%d", idx))
		ap.FilterArgs = append(ap.FilterArgs, *p.UpdatedBefore)
	}

	if p.SortBy != nil {
		for _, col := range allowedSortCols {
			if strings.EqualFold(*p.SortBy, col) {
				ap.SortBy = col
				break
			}
		}
	}
	if p.Order != nil && strings.ToUpper(*p.Order) == "ASC" {
		ap.Order = "ASC"
	}

	return ap
}

// ParseFromQuery reads PaginationConditions from HTTP query parameters.
//
//	GET /resource?limit=20&offset=40&sortBy=created_at&order=DESC
//	GET /resource?createdAfter=2024-01-01T00:00:00Z&createdBefore=2024-12-31T23:59:59Z
func ParseFromQuery(r *http.Request) PaginationConditions {
	q := r.URL.Query()
	p := PaginationConditions{}

	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			p.Limit = &n
		}
	}
	if v := q.Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			p.Offset = &n
		}
	}
	if v := q.Get("sortBy"); v != "" {
		p.SortBy = &v
	}
	if v := q.Get("order"); v != "" {
		p.Order = &v
	}
	if v := q.Get("createdAfter"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			p.CreatedAfter = &t
		}
	}
	if v := q.Get("createdBefore"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			p.CreatedBefore = &t
		}
	}
	if v := q.Get("updatedAfter"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			p.UpdatedAfter = &t
		}
	}
	if v := q.Get("updatedBefore"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			p.UpdatedBefore = &t
		}
	}

	return p
}
