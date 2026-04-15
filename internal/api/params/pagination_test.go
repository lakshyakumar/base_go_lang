package params

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ── Apply ─────────────────────────────────────────────────────────────────────

func TestApply_DefaultsToUpdatedAtDesc(t *testing.T) {
	ap := PaginationConditions{}.Apply(AllowedColumns{
		Sortable: []string{"updated_at", "created_at", "email"},
	})

	assert.Equal(t, "updated_at", ap.SortBy)
	assert.Equal(t, "DESC", ap.Order)
	assert.Equal(t, 20, ap.Limit)
	assert.Equal(t, 0, ap.Offset)
}

func TestApply_DefaultsToFirstSortableWhenNoUpdatedAt(t *testing.T) {
	ap := PaginationConditions{}.Apply(AllowedColumns{
		Sortable: []string{"email", "created_at"},
	})

	assert.Equal(t, "email", ap.SortBy)
}

func TestApply_SortByAllowlistCaseInsensitive(t *testing.T) {
	sortBy := "Email"
	ap := PaginationConditions{SortBy: &sortBy}.Apply(AllowedColumns{
		Sortable: []string{"updated_at", "email"},
	})

	assert.Equal(t, "email", ap.SortBy)
}

func TestApply_SortByUnknownColumnFallsBackToDefault(t *testing.T) {
	sortBy := "password_hash" // not in allowlist
	ap := PaginationConditions{SortBy: &sortBy}.Apply(AllowedColumns{
		Sortable: []string{"updated_at", "email"},
	})

	assert.Equal(t, "updated_at", ap.SortBy)
}

func TestApply_OrderOnlyAcceptsAsc(t *testing.T) {
	order := "asc"
	ap := PaginationConditions{Order: &order}.Apply(AllowedColumns{
		Sortable: []string{"updated_at"},
	})
	assert.Equal(t, "ASC", ap.Order)

	order = "garbage"
	ap = PaginationConditions{Order: &order}.Apply(AllowedColumns{
		Sortable: []string{"updated_at"},
	})
	assert.Equal(t, "DESC", ap.Order)
}

func TestApply_LimitClampedTo100(t *testing.T) {
	over := 500
	ap := PaginationConditions{Limit: &over}.Apply(AllowedColumns{Sortable: []string{"id"}})
	assert.Equal(t, 20, ap.Limit)

	under := -5
	ap = PaginationConditions{Limit: &under}.Apply(AllowedColumns{Sortable: []string{"id"}})
	assert.Equal(t, 20, ap.Limit)
}

func TestApply_PanicsOnEmptySortable(t *testing.T) {
	assert.Panics(t, func() {
		PaginationConditions{}.Apply(AllowedColumns{})
	})
}

// ── ColumnFilters (ILIKE contains) ────────────────────────────────────────────

func TestApply_ColumnFilter_BuildsIlikeClause(t *testing.T) {
	p := PaginationConditions{
		ColumnFilters: map[string]string{"email": "acme"},
	}
	ap := p.Apply(AllowedColumns{
		Sortable:   []string{"id"},
		Searchable: []string{"email"},
	})

	require.Len(t, ap.WhereClauses, 1)
	assert.Equal(t, `email ILIKE $1 ESCAPE '\'`, ap.WhereClauses[0])
	assert.Equal(t, []any{"%acme%"}, ap.FilterArgs)
}

func TestApply_ColumnFilter_EscapesWildcards(t *testing.T) {
	p := PaginationConditions{
		ColumnFilters: map[string]string{"email": `100%_\done`},
	}
	ap := p.Apply(AllowedColumns{
		Sortable:   []string{"id"},
		Searchable: []string{"email"},
	})

	// \ → \\, % → \%, _ → \_
	assert.Equal(t, []any{`%100\%\_\\done%`}, ap.FilterArgs)
}

func TestApply_ColumnFilter_DropsUnknownColumns(t *testing.T) {
	p := PaginationConditions{
		ColumnFilters: map[string]string{
			"password_hash": "pwned", // not in Searchable
			"email":         "ok",
		},
	}
	ap := p.Apply(AllowedColumns{
		Sortable:   []string{"id"},
		Searchable: []string{"email"},
	})

	require.Len(t, ap.WhereClauses, 1)
	assert.Equal(t, `email ILIKE $1 ESCAPE '\'`, ap.WhereClauses[0])
}

func TestApply_ColumnFilter_EmptyNeedleIsDropped(t *testing.T) {
	p := PaginationConditions{
		ColumnFilters: map[string]string{"email": "   "},
	}
	ap := p.Apply(AllowedColumns{
		Sortable:   []string{"id"},
		Searchable: []string{"email"},
	})

	assert.Empty(t, ap.WhereClauses)
}

// ── DateFilters ───────────────────────────────────────────────────────────────

func TestApply_DateFilter_AfterAndBefore(t *testing.T) {
	after := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	before := time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC)
	p := PaginationConditions{
		DateFilters: map[string]DateRange{
			"created_at": {After: &after, Before: &before},
		},
	}
	ap := p.Apply(AllowedColumns{
		Sortable:  []string{"id"},
		DateRange: []string{"created_at"},
	})

	require.Len(t, ap.WhereClauses, 2)
	assert.Equal(t, "created_at >= $1", ap.WhereClauses[0])
	assert.Equal(t, "created_at <= $2", ap.WhereClauses[1])
	assert.Equal(t, []any{after, before}, ap.FilterArgs)
}

func TestApply_DateFilter_DropsUnknownColumns(t *testing.T) {
	ts := time.Now()
	p := PaginationConditions{
		DateFilters: map[string]DateRange{"deleted_at": {After: &ts}},
	}
	ap := p.Apply(AllowedColumns{
		Sortable:  []string{"id"},
		DateRange: []string{"created_at"},
	})

	assert.Empty(t, ap.WhereClauses)
}

func TestApply_MixedFilters_AssignsSequentialPlaceholders(t *testing.T) {
	after := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	p := PaginationConditions{
		ColumnFilters: map[string]string{"email": "acme"},
		DateFilters:   map[string]DateRange{"created_at": {After: &after}},
	}
	ap := p.Apply(AllowedColumns{
		Sortable:   []string{"id"},
		Searchable: []string{"email"},
		DateRange:  []string{"created_at"},
	})

	require.Len(t, ap.WhereClauses, 2)
	assert.Equal(t, `email ILIKE $1 ESCAPE '\'`, ap.WhereClauses[0])
	assert.Equal(t, "created_at >= $2", ap.WhereClauses[1])
	assert.Equal(t, []any{"%acme%", after}, ap.FilterArgs)
}

// ── WhereSQL / TailSQL ────────────────────────────────────────────────────────

func TestWhereSQL_AppendsWithAnd(t *testing.T) {
	ap := AppliedPagination{
		WhereClauses: []string{"email ILIKE $1", "created_at >= $2"},
	}
	assert.Equal(t,
		"deleted_at IS NULL AND email ILIKE $1 AND created_at >= $2",
		ap.WhereSQL("deleted_at IS NULL"),
	)
}

func TestTailSQL_PlaceholdersFollowFilterArgs(t *testing.T) {
	ap := AppliedPagination{
		FilterArgs: []any{"x", "y"},
		SortBy:     "updated_at",
		Order:      "DESC",
		Limit:      25,
		Offset:     50,
	}
	sql, args := ap.TailSQL(0)
	assert.Equal(t, "ORDER BY updated_at DESC LIMIT $3 OFFSET $4", sql)
	assert.Equal(t, []any{25, 50}, args)
}

// ── ParseFromQuery ────────────────────────────────────────────────────────────

func TestParseFromQuery_BasicPagination(t *testing.T) {
	r := httptest.NewRequest("GET", "/users?limit=10&offset=30&sortBy=email&order=asc", nil)
	p := ParseFromQuery(r)

	require.NotNil(t, p.Limit)
	assert.Equal(t, 10, *p.Limit)
	require.NotNil(t, p.Offset)
	assert.Equal(t, 30, *p.Offset)
	require.NotNil(t, p.SortBy)
	assert.Equal(t, "email", *p.SortBy)
	require.NotNil(t, p.Order)
	assert.Equal(t, "asc", *p.Order)
}

func TestParseFromQuery_ColumnFilters(t *testing.T) {
	r := httptest.NewRequest("GET", "/users?f.email=acme&f.first_name=jane", nil)
	p := ParseFromQuery(r)

	assert.Equal(t, map[string]string{
		"email":      "acme",
		"first_name": "jane",
	}, p.ColumnFilters)
}

func TestParseFromQuery_DateFilters(t *testing.T) {
	r := httptest.NewRequest("GET",
		"/users?dateFrom.created_at=2024-01-01T00:00:00Z&dateTo.created_at=2024-12-31T23:59:59Z",
		nil,
	)
	p := ParseFromQuery(r)

	require.Contains(t, p.DateFilters, "created_at")
	dr := p.DateFilters["created_at"]
	require.NotNil(t, dr.After)
	require.NotNil(t, dr.Before)
	assert.Equal(t, 2024, dr.After.Year())
	assert.Equal(t, 12, int(dr.Before.Month()))
}

func TestParseFromQuery_IgnoresMalformedDates(t *testing.T) {
	r := httptest.NewRequest("GET", "/users?dateFrom.created_at=not-a-date", nil)
	p := ParseFromQuery(r)

	assert.Empty(t, p.DateFilters)
}

func TestParseFromQuery_IgnoresEmptyColumnSuffix(t *testing.T) {
	r := httptest.NewRequest("GET", "/users?f.=nothing&dateFrom.=nothing", nil)
	p := ParseFromQuery(r)

	assert.Empty(t, p.ColumnFilters)
	assert.Empty(t, p.DateFilters)
}
