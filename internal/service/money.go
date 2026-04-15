package service

import (
	"errors"
	"math/big"
	"strings"

	"github.com/google/uuid"
)

// Money is a currency-scoped integer amount in the smallest unit of the currency.
//
// Amount is always interpreted relative to the currency's `decimals` column in DB.
// Example: for USDT (decimals=6), Amount=100500000 represents the human amount "100.500000".
//
// All arithmetic operations require matching CurrencyID. Cross-currency math must
// go through an exchange-rate layer, not through these helpers — otherwise the
// smallest-unit assumption collapses.
type Money struct {
	CurrencyID uuid.UUID
	Amount     *big.Int
}

// Sentinel errors for money math.
var (
	ErrCurrencyMismatch   = errors.New("money: currency IDs differ")
	ErrDivideByZero       = errors.New("money: divide by zero")
	ErrInvalidAmount      = errors.New("money: invalid amount")
	ErrDecimalsOutOfRange = errors.New("money: decimals out of range")
)

// maxDecimals caps the decimals argument to prevent DoS via absurdly wide inputs.
// 36 comfortably covers every mainstream chain (ETH = 18, BTC = 8, near-Solana ≤ 24).
const maxDecimals = 36

// NewMoney returns a Money with a fresh big.Int copy of amount.
// Passing nil yields a zero-value amount. Callers may freely reuse the input.
func NewMoney(currencyID uuid.UUID, amount *big.Int) Money {
	out := new(big.Int)
	if amount != nil {
		out.Set(amount)
	}
	return Money{CurrencyID: currencyID, Amount: out}
}

// amountOrZero returns m.Amount, or a zero big.Int if nil. Guards the math helpers
// against zero-value Money structs leaking in from unchecked callers.
func amountOrZero(m Money) *big.Int {
	if m.Amount == nil {
		return new(big.Int)
	}
	return m.Amount
}

// AddMoney returns a + b. Returns ErrCurrencyMismatch if the currencies differ.
func AddMoney(a, b Money) (Money, error) {
	if a.CurrencyID != b.CurrencyID {
		return Money{}, ErrCurrencyMismatch
	}
	return Money{
		CurrencyID: a.CurrencyID,
		Amount:     new(big.Int).Add(amountOrZero(a), amountOrZero(b)),
	}, nil
}

// SubtractMoney returns a - b. Result may be negative. Returns ErrCurrencyMismatch
// if the currencies differ. This is a general arithmetic helper, not ledger math —
// ledger legs are strictly non-negative and get their sign from DR/CR direction.
func SubtractMoney(a, b Money) (Money, error) {
	if a.CurrencyID != b.CurrencyID {
		return Money{}, ErrCurrencyMismatch
	}
	return Money{
		CurrencyID: a.CurrencyID,
		Amount:     new(big.Int).Sub(amountOrZero(a), amountOrZero(b)),
	}, nil
}

// DeltaMoney returns the signed difference a - b.
// Same math as SubtractMoney — kept as a distinct name for call-site clarity
// when the intent is "change in value over time" (e.g. balance snapshots).
func DeltaMoney(a, b Money) (Money, error) {
	return SubtractMoney(a, b)
}

// MultiplyMoney returns m * factor. Factor is a dimensionless integer.
//
// For fractional rates (e.g. 0.5% fee), scale to an integer numerator first:
//
//	// 0.5% of m → multiply by 5, divide by 1000
//	scaled, _ := MultiplyMoney(m, big.NewInt(5))
//	fee, _ := DivideMoney(scaled, big.NewInt(1000))
//
// Returns ErrInvalidAmount if factor is nil.
func MultiplyMoney(m Money, factor *big.Int) (Money, error) {
	if factor == nil {
		return Money{}, ErrInvalidAmount
	}
	return Money{
		CurrencyID: m.CurrencyID,
		Amount:     new(big.Int).Mul(amountOrZero(m), factor),
	}, nil
}

// DivideMoney returns m / divisor using Euclidean (floor) integer division.
// The remainder is silently dropped — callers that need lossless splits must
// call (*big.Int).DivMod on Amount directly.
//
// Returns ErrDivideByZero if divisor is nil or zero.
func DivideMoney(m Money, divisor *big.Int) (Money, error) {
	if divisor == nil || divisor.Sign() == 0 {
		return Money{}, ErrDivideByZero
	}
	// Div is Euclidean floor division (remainder always non-negative). For positive
	// amounts — the common case — it matches truncation, so no surprises.
	return Money{
		CurrencyID: m.CurrencyID,
		Amount:     new(big.Int).Div(amountOrZero(m), divisor),
	}, nil
}

// ParseMoney converts a human-readable decimal string into a Money value in the
// currency's smallest unit.
//
// Accepted forms:
//
//	"100"          → 100 * 10^decimals
//	"100.5"        → 100.5 * 10^decimals  (zero-padded to `decimals` fractional digits)
//	"0.000001"     → 1 when decimals=6
//	".5"           → 0.5
//	"-0.01"        → negative amount
//	"100.5000001"  → TRUNCATED to decimals (no rounding — CLAUDE.md forbids float semantics)
//
// Returns ErrInvalidAmount for malformed input and ErrDecimalsOutOfRange for
// decimals outside [0, 36].
func ParseMoney(currencyID uuid.UUID, decimals int, human string) (Money, error) {
	if decimals < 0 || decimals > maxDecimals {
		return Money{}, ErrDecimalsOutOfRange
	}

	s := strings.TrimSpace(human)
	if s == "" {
		return Money{}, ErrInvalidAmount
	}

	negative := false
	switch s[0] {
	case '+':
		s = s[1:]
	case '-':
		negative = true
		s = s[1:]
	}
	if s == "" {
		return Money{}, ErrInvalidAmount
	}

	intPart, fracPart := s, ""
	if dot := strings.IndexByte(s, '.'); dot >= 0 {
		intPart = s[:dot]
		fracPart = s[dot+1:]
	}
	if intPart == "" && fracPart == "" {
		return Money{}, ErrInvalidAmount
	}
	for _, r := range intPart {
		if r < '0' || r > '9' {
			return Money{}, ErrInvalidAmount
		}
	}
	for _, r := range fracPart {
		if r < '0' || r > '9' {
			return Money{}, ErrInvalidAmount
		}
	}

	// Truncate / zero-pad the fractional part to exactly `decimals` digits.
	// Truncation (not rounding) is a deliberate CLAUDE.md stance — all rounding
	// decisions must be explicit at the call site, not hidden in a parser.
	if len(fracPart) > decimals {
		fracPart = fracPart[:decimals]
	} else if len(fracPart) < decimals {
		fracPart += strings.Repeat("0", decimals-len(fracPart))
	}

	combined := intPart + fracPart
	trimmed := strings.TrimLeft(combined, "0")
	if trimmed == "" {
		trimmed = "0"
	}

	amount, ok := new(big.Int).SetString(trimmed, 10)
	if !ok {
		return Money{}, ErrInvalidAmount
	}
	if negative && amount.Sign() != 0 {
		amount.Neg(amount)
	}
	return Money{CurrencyID: currencyID, Amount: amount}, nil
}

// FormatMoney returns Amount as a human-readable decimal string with exactly
// `decimals` fractional digits. Trailing zeros are preserved.
//
// Examples with decimals=6:
//
//	Amount=100500000  → "100.500000"
//	Amount=1          → "0.000001"
//	Amount=-10050     → "-0.010050"
//	Amount=0          → "0.000000"
//
// Returns ErrDecimalsOutOfRange for decimals outside [0, 36] and ErrInvalidAmount
// if Amount is nil.
func FormatMoney(m Money, decimals int) (string, error) {
	if decimals < 0 || decimals > maxDecimals {
		return "", ErrDecimalsOutOfRange
	}
	if m.Amount == nil {
		return "", ErrInvalidAmount
	}

	sign := ""
	abs := new(big.Int).Abs(m.Amount)
	if m.Amount.Sign() < 0 {
		sign = "-"
	}
	if decimals == 0 {
		return sign + abs.String(), nil
	}

	digits := abs.String()
	if len(digits) <= decimals {
		digits = strings.Repeat("0", decimals-len(digits)+1) + digits
	}
	intPart := digits[:len(digits)-decimals]
	fracPart := digits[len(digits)-decimals:]
	return sign + intPart + "." + fracPart, nil
}
