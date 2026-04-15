package service

import (
	"math/big"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ── helpers ───────────────────────────────────────────────────────────────────

var (
	usdtID = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	usdID  = uuid.MustParse("22222222-2222-2222-2222-222222222222")
)

func bi(n int64) *big.Int { return big.NewInt(n) }
func m(cid uuid.UUID, n int64) Money {
	return Money{CurrencyID: cid, Amount: big.NewInt(n)}
}

// ── Arithmetic ────────────────────────────────────────────────────────────────

func TestAddMoney_Happy(t *testing.T) {
	got, err := AddMoney(m(usdtID, 100), m(usdtID, 50))
	require.NoError(t, err)
	assert.Equal(t, int64(150), got.Amount.Int64())
	assert.Equal(t, usdtID, got.CurrencyID)
}

func TestAddMoney_MismatchedCurrency(t *testing.T) {
	_, err := AddMoney(m(usdtID, 100), m(usdID, 50))
	assert.ErrorIs(t, err, ErrCurrencyMismatch)
}

func TestSubtractMoney_AllowsNegativeResult(t *testing.T) {
	got, err := SubtractMoney(m(usdtID, 50), m(usdtID, 200))
	require.NoError(t, err)
	assert.Equal(t, int64(-150), got.Amount.Int64())
}

func TestDeltaMoney_SameAsSubtract(t *testing.T) {
	sub, _ := SubtractMoney(m(usdtID, 10), m(usdtID, 3))
	del, _ := DeltaMoney(m(usdtID, 10), m(usdtID, 3))
	assert.Equal(t, sub.Amount.String(), del.Amount.String())
}

func TestDeltaMoney_MismatchedCurrency(t *testing.T) {
	_, err := DeltaMoney(m(usdtID, 10), m(usdID, 3))
	assert.ErrorIs(t, err, ErrCurrencyMismatch)
}

func TestMultiplyMoney_Happy(t *testing.T) {
	got, err := MultiplyMoney(m(usdtID, 100), bi(7))
	require.NoError(t, err)
	assert.Equal(t, int64(700), got.Amount.Int64())
}

func TestMultiplyMoney_NilFactor(t *testing.T) {
	_, err := MultiplyMoney(m(usdtID, 100), nil)
	assert.ErrorIs(t, err, ErrInvalidAmount)
}

func TestDivideMoney_FloorDivision(t *testing.T) {
	// 10 / 3 = 3 remainder 1 (dropped)
	got, err := DivideMoney(m(usdtID, 10), bi(3))
	require.NoError(t, err)
	assert.Equal(t, int64(3), got.Amount.Int64())
}

func TestDivideMoney_NegativeDividendEuclidean(t *testing.T) {
	// -10 / 3: Euclidean floor = -4 (remainder 2, non-negative).
	got, err := DivideMoney(m(usdtID, -10), bi(3))
	require.NoError(t, err)
	assert.Equal(t, int64(-4), got.Amount.Int64())
}

func TestDivideMoney_ZeroDivisor(t *testing.T) {
	_, err := DivideMoney(m(usdtID, 100), bi(0))
	assert.ErrorIs(t, err, ErrDivideByZero)
}

func TestDivideMoney_NilDivisor(t *testing.T) {
	_, err := DivideMoney(m(usdtID, 100), nil)
	assert.ErrorIs(t, err, ErrDivideByZero)
}

func TestMathHelpers_HandleNilAmount(t *testing.T) {
	// Zero-value Money (Amount=nil) should be treated as zero, not panic.
	zero := Money{CurrencyID: usdtID}
	got, err := AddMoney(zero, m(usdtID, 42))
	require.NoError(t, err)
	assert.Equal(t, int64(42), got.Amount.Int64())
}

func TestNewMoney_CopiesAmount(t *testing.T) {
	src := big.NewInt(100)
	mv := NewMoney(usdtID, src)
	src.SetInt64(999) // mutate source
	assert.Equal(t, int64(100), mv.Amount.Int64(), "NewMoney should not alias caller's big.Int")
}

// ── ParseMoney ────────────────────────────────────────────────────────────────

func TestParseMoney_Integer(t *testing.T) {
	got, err := ParseMoney(usdtID, 6, "100")
	require.NoError(t, err)
	assert.Equal(t, "100000000", got.Amount.String()) // 100 * 1e6
}

func TestParseMoney_FractionalPadsZeros(t *testing.T) {
	got, err := ParseMoney(usdtID, 6, "100.5")
	require.NoError(t, err)
	assert.Equal(t, "100500000", got.Amount.String())
}

func TestParseMoney_FractionalTruncates(t *testing.T) {
	// 100.5000001 at 6 decimals → truncate to 100.500000 (no rounding).
	got, err := ParseMoney(usdtID, 6, "100.5000001")
	require.NoError(t, err)
	assert.Equal(t, "100500000", got.Amount.String())
}

func TestParseMoney_SmallAmount(t *testing.T) {
	got, err := ParseMoney(usdtID, 6, "0.000001")
	require.NoError(t, err)
	assert.Equal(t, "1", got.Amount.String())
}

func TestParseMoney_Negative(t *testing.T) {
	got, err := ParseMoney(usdtID, 6, "-0.5")
	require.NoError(t, err)
	assert.Equal(t, "-500000", got.Amount.String())
}

func TestParseMoney_LeadingDot(t *testing.T) {
	got, err := ParseMoney(usdtID, 2, ".5")
	require.NoError(t, err)
	assert.Equal(t, "50", got.Amount.String())
}

func TestParseMoney_TrailingDot(t *testing.T) {
	got, err := ParseMoney(usdtID, 2, "5.")
	require.NoError(t, err)
	assert.Equal(t, "500", got.Amount.String())
}

func TestParseMoney_Zero(t *testing.T) {
	got, err := ParseMoney(usdtID, 2, "0")
	require.NoError(t, err)
	assert.Equal(t, "0", got.Amount.String())
}

func TestParseMoney_ZeroDecimals(t *testing.T) {
	got, err := ParseMoney(usdtID, 0, "42")
	require.NoError(t, err)
	assert.Equal(t, "42", got.Amount.String())
}

func TestParseMoney_ETH18Decimals(t *testing.T) {
	// 1 ETH = 10^18 wei
	got, err := ParseMoney(usdtID, 18, "1")
	require.NoError(t, err)
	assert.Equal(t, "1000000000000000000", got.Amount.String())
}

func TestParseMoney_Rejects(t *testing.T) {
	cases := map[string]string{
		"empty":       "",
		"spaces":      "   ",
		"non-numeric": "abc",
		"letter-mid":  "10a0",
		"two dots":    "1.2.3",
		"just minus":  "-",
		"just dot":    ".",
		"minus plus":  "+-1",
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := ParseMoney(usdtID, 6, input)
			assert.ErrorIs(t, err, ErrInvalidAmount)
		})
	}
}

func TestParseMoney_RejectsDecimalsOutOfRange(t *testing.T) {
	_, err := ParseMoney(usdtID, -1, "1")
	assert.ErrorIs(t, err, ErrDecimalsOutOfRange)
	_, err = ParseMoney(usdtID, 100, "1")
	assert.ErrorIs(t, err, ErrDecimalsOutOfRange)
}

// ── FormatMoney ───────────────────────────────────────────────────────────────

func TestFormatMoney_Positive(t *testing.T) {
	got, err := FormatMoney(m(usdtID, 100500000), 6)
	require.NoError(t, err)
	assert.Equal(t, "100.500000", got)
}

func TestFormatMoney_SmallAmount(t *testing.T) {
	got, err := FormatMoney(m(usdtID, 1), 6)
	require.NoError(t, err)
	assert.Equal(t, "0.000001", got)
}

func TestFormatMoney_Negative(t *testing.T) {
	got, err := FormatMoney(m(usdtID, -10050), 6)
	require.NoError(t, err)
	assert.Equal(t, "-0.010050", got)
}

func TestFormatMoney_Zero(t *testing.T) {
	got, err := FormatMoney(m(usdtID, 0), 6)
	require.NoError(t, err)
	assert.Equal(t, "0.000000", got)
}

func TestFormatMoney_ZeroDecimals(t *testing.T) {
	got, err := FormatMoney(m(usdtID, 42), 0)
	require.NoError(t, err)
	assert.Equal(t, "42", got)
}

func TestFormatMoney_NilAmount(t *testing.T) {
	_, err := FormatMoney(Money{CurrencyID: usdtID}, 6)
	assert.ErrorIs(t, err, ErrInvalidAmount)
}

func TestParseFormat_RoundTrip(t *testing.T) {
	cases := []string{
		"0.000000",
		"100.500000",
		"0.000001",
		"1000000.123456",
	}
	for _, s := range cases {
		t.Run(s, func(t *testing.T) {
			parsed, err := ParseMoney(usdtID, 6, s)
			require.NoError(t, err)
			formatted, err := FormatMoney(parsed, 6)
			require.NoError(t, err)
			assert.Equal(t, s, formatted)
		})
	}
}
