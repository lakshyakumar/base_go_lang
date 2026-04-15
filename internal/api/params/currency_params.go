package params

// CurrencyResponse is the single-row payload for currency endpoints.
//
// Amount values elsewhere in the API are strings in the smallest unit — Decimals
// tells the client how to format them for display (NUMERIC(78,0) means we never
// emit floats).
type CurrencyResponse struct {
	ID        string  `json:"id"`
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Type      string  `json:"type"`              // "fiat" | "crypto" | "token"
	Network   *string `json:"network,omitempty"` // nil for fiat
	Decimals  int     `json:"decimals"`
	LogoURL   *string `json:"logoUrl,omitempty"`
	CreatedAt string  `json:"createdAt"`
	UpdatedAt string  `json:"updatedAt"`
}

// ListCurrenciesResponse is the paginated list payload for GET /currencies.
type ListCurrenciesResponse struct {
	Currencies []CurrencyResponse `json:"currencies"`
	Total      int64              `json:"total"`
	Limit      int                `json:"limit"`
	Offset     int                `json:"offset"`
}
