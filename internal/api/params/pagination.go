package params

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// DateRange is an inclusive timestamp range filter.
// After → column >= After; Before → column <= Before.
type DateRange struct {
	After  *time.Time `json:"after,omitempty"`
	Before *time.Time `json:"before,omitempty"`
}

// PaginationConditions holds filter + pagination controls for list queries.
// All scalar fields are pointers — nil means "not provided" and the default is applied.
//
// Filters use per-endpoint allowlists enforced by Apply, so unknown columns
// are silently dropped (never injected into SQL).
type PaginationConditions struct {
	Limit  *int    `json:"limit"`
	Offset *int    `json:"offset"`
	SortBy *string `json:"sortBy"`
	Order  *string `json:"order"` // "ASC" or "DESC"

	// ColumnFilters maps a snake_case column name → substring to match.
	// Produces a parameterised "col ILIKE '%value%' ESCAPE '\'" clause.
	ColumnFilters map[string]string `json:"columnFilters,omitempty"`

	// DateFilters maps a snake_case column name → DateRange.
	// Produces "col >= $n" and/or "col <= $n" clauses.
	DateFilters map[string]DateRange `json:"dateFilters,omitempty"`
}

// AllowedColumns declares the per-endpoint whitelists for filter / sort grammar.
// Every list endpoint must define at least one Sortable column.
type AllowedColumns struct {
	// Sortable is the whitelist for ORDER BY. If "updated_at" is present it is
	// used as the default when no sortBy is supplied; otherwise Sortable[0] wins.
	Sortable []string
	// Searchable lists columns that accept `?f.<col>=needle` ILIKE contains filters.
	// Only string / text columns belong here.
	Searchable []string
	// DateRange lists columns that accept `?dateFrom.<col>` / `?dateTo.<col>`
	// range filters. Only timestamp columns belong here.
	DateRange []string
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
	WhereClauses []string
	// FilterArgs are the argument values for WhereClauses in positional order.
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
//
// baseWhere must be a static, trusted expression (e.g. "deleted_at IS NULL",
// "1=1"). It is never parameterised here.
func (ap AppliedPagination) WhereSQL(baseWhere string) string {
	where := baseWhere
	for _, w := range ap.WhereClauses {
		where += " AND " + w
	}
	return where
}

// TailSQL returns the ORDER BY / LIMIT / OFFSET clause and its two args.
//
// baseArgIdx is the number of positional args the query already uses before
// the filter args (typically 0 for list endpoints). The returned placeholders
// are numbered after FilterArgs so the caller can append both slices safely.
func (ap AppliedPagination) TailSQL(baseArgIdx int) (sql string, args []any) {
	limitIdx := baseArgIdx + len(ap.FilterArgs) + 1
	offsetIdx := limitIdx + 1
	sql = fmt.Sprintf("ORDER BY %s %s LIMIT $%d OFFSET $%d",
		ap.SortBy, ap.Order, limitIdx, offsetIdx)
	args = []any{ap.Limit, ap.Offset}
	return
}

// Apply resolves PaginationConditions into SQL fragments given per-endpoint allowlists.
// Panics if Sortable is empty — every list endpoint must declare at least one sortable column.
//
// baseArgOffset is the number of positional parameters the caller has already
// reserved for its own scoping predicate (e.g. "user_id = $1"). Filter
// placeholders are numbered starting at baseArgOffset+1 so they don't collide.
// Pass 0 when the base WHERE is argument-less (most list endpoints).
func (p PaginationConditions) Apply(allowed AllowedColumns, baseArgOffset ...int) AppliedPagination {
	if len(allowed.Sortable) == 0 {
		panic("pagination: AllowedColumns.Sortable must have at least one column")
	}

	ap := AppliedPagination{
		SortBy: defaultSortColumn(allowed.Sortable),
		Order:  "DESC",
		Limit:  p.ResolvedLimit(),
		Offset: p.ResolvedOffset(),
	}

	searchable := asSet(allowed.Searchable)
	dateable := asSet(allowed.DateRange)

	idx := 0
	if len(baseArgOffset) > 0 {
		idx = baseArgOffset[0]
	}

	// ILIKE contains filters — iterate in sorted column order for deterministic SQL.
	for _, col := range sortedStringKeys(p.ColumnFilters) {
		if _, ok := searchable[col]; !ok {
			continue // unknown column; defensive against forged query strings.
		}
		needle := strings.TrimSpace(p.ColumnFilters[col])
		if needle == "" {
			continue
		}
		idx++
		ap.WhereClauses = append(ap.WhereClauses, fmt.Sprintf(`%s ILIKE $%d ESCAPE '\'`, col, idx))
		ap.FilterArgs = append(ap.FilterArgs, "%"+escapeLike(needle)+"%")
	}

	// Date range filters — iterate in sorted column order for deterministic SQL.
	for _, col := range sortedDateKeys(p.DateFilters) {
		if _, ok := dateable[col]; !ok {
			continue
		}
		dr := p.DateFilters[col]
		if dr.After != nil {
			idx++
			ap.WhereClauses = append(ap.WhereClauses, fmt.Sprintf("%s >= $%d", col, idx))
			ap.FilterArgs = append(ap.FilterArgs, *dr.After)
		}
		if dr.Before != nil {
			idx++
			ap.WhereClauses = append(ap.WhereClauses, fmt.Sprintf("%s <= $%d", col, idx))
			ap.FilterArgs = append(ap.FilterArgs, *dr.Before)
		}
	}

	if p.SortBy != nil {
		for _, col := range allowed.Sortable {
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

// defaultSortColumn picks "updated_at" when sortable, else the first entry.
// Rationale: most admin tables surface the most recently touched rows first.
func defaultSortColumn(sortable []string) string {
	for _, c := range sortable {
		if c == "updated_at" {
			return c
		}
	}
	return sortable[0]
}

func asSet(cols []string) map[string]struct{} {
	m := make(map[string]struct{}, len(cols))
	for _, c := range cols {
		m[c] = struct{}{}
	}
	return m
}

func sortedStringKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func sortedDateKeys(m map[string]DateRange) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// escapeLike backslash-escapes the PostgreSQL ILIKE wildcards so user input
// behaves as a literal substring match. Paired with `ESCAPE '\'` in the SQL.
func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}

// ParseFromQuery reads PaginationConditions from HTTP query parameters.
//
// Grammar:
//
//	?limit=20&offset=40
//	?sortBy=updated_at&order=desc
//	?f.<col>=needle            → ILIKE '%needle%' on col (contains)
//	?dateFrom.<col>=<RFC3339>  → col >= ts
//	?dateTo.<col>=<RFC3339>    → col <= ts
//
// Unknown columns are kept here but dropped by Apply against the per-endpoint
// allowlist, so there's no way to inject arbitrary SQL.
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

	for key, values := range q {
		if len(values) == 0 || values[0] == "" {
			continue
		}
		switch {
		case strings.HasPrefix(key, "f."):
			col := strings.TrimPrefix(key, "f.")
			if col == "" {
				continue
			}
			if p.ColumnFilters == nil {
				p.ColumnFilters = make(map[string]string)
			}
			p.ColumnFilters[col] = values[0]
		case strings.HasPrefix(key, "dateFrom."):
			col := strings.TrimPrefix(key, "dateFrom.")
			if col == "" {
				continue
			}
			t, err := time.Parse(time.RFC3339, values[0])
			if err != nil {
				continue
			}
			if p.DateFilters == nil {
				p.DateFilters = make(map[string]DateRange)
			}
			dr := p.DateFilters[col]
			dr.After = &t
			p.DateFilters[col] = dr
		case strings.HasPrefix(key, "dateTo."):
			col := strings.TrimPrefix(key, "dateTo.")
			if col == "" {
				continue
			}
			t, err := time.Parse(time.RFC3339, values[0])
			if err != nil {
				continue
			}
			if p.DateFilters == nil {
				p.DateFilters = make(map[string]DateRange)
			}
			dr := p.DateFilters[col]
			dr.Before = &t
			p.DateFilters[col] = dr
		}
	}

	return p
}
