package models

// Currency represents a supported asset — fiat, native crypto, or on-chain token.
// The same token (e.g. USDT) can appear as multiple rows, one per network.
type Currency struct {
	BaseModel
	Code      string  `db:"code"       json:"code"`
	Name      string  `db:"name"       json:"name"`
	Type      string  `db:"type"       json:"type"`    // "fiat" | "crypto" | "token"
	Network   *string `db:"network"    json:"network"` // nil for fiat currencies
	IsTestnet bool    `db:"is_testnet" json:"isTestnet"`
	Decimals  int     `db:"decimals"   json:"decimals"`
	LogoURL   *string `db:"logo_url"   json:"logoUrl"` // URL to the currency logo image
}
