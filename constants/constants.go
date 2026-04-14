package constants

// Network identifiers — used in account naming and journal entry metadata.
const (
	NETWORK_ETHEREUM = "ethereum"
	NETWORK_TRON     = "tron"
	NETWORK_SOLANA   = "solana"
	NETWORK_BITCOIN  = "bitcoin"
)

// Currency identifiers — must match the `code` column in the currencies table.
const (
	CURRENCY_USDC = "USDC"
	CURRENCY_USDT = "USDT"
	CURRENCY_BTC  = "BTC"
	CURRENCY_ETH  = "ETH"
	CURRENCY_SOL  = "SOL"
)

// API versioning.
const (
	API_VERSION = "v1"
)
