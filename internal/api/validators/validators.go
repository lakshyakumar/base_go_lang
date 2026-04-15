package validators

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/go-playground/validator/v10"
)

// V is the application-wide validator instance.
// Always call SetupValidators() once at startup before using it.
var V = validator.New()

// SetupValidators registers all custom validation tags on V and configures it
// to report JSON field names in errors instead of Go struct field names.
// Call once from main() before the server starts.
func SetupValidators() {
	// Use json tag names in validation errors so the client sees "email" not "Email".
	V.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	registrations := []struct {
		tag string
		fn  validator.Func
	}{
		{"currency_code", validateCurrencyCode},
		{"blockchain_family", validateBlockchainFamily},
		{"blockchain_network", validateBlockchainNetwork},
		{"tx_hash", validateTxHash},
		{"password_complexity", passwordComplexityValidator},
		{"identifier_format", identifierFormatValidator},
		{"order_direction", validateOrderDirection},
		{"phone_e164", validatePhoneE164},
	}

	for _, reg := range registrations {
		if err := V.RegisterValidation(reg.tag, reg.fn); err != nil {
			logger.Log.Errorf("validators.SetupValidators: failed to register %s: %v", reg.tag, err)
		}
	}

	logger.Log.Infof("validators.SetupValidators: all validators registered")
}

// ── Custom validators ─────────────────────────────────────────────────────────

// validateCurrencyCode accepts the currencies seeded in the database.
// Extend this list whenever a new currency is added via migration + seed.
func validateCurrencyCode(fl validator.FieldLevel) bool {
	switch fl.Field().String() {
	case "USDC", "USDT", "BTC", "ETH", "SOL":
		return true
	}
	return false
}

// validateBlockchainFamily groups networks by their underlying protocol family.
func validateBlockchainFamily(fl validator.FieldLevel) bool {
	switch fl.Field().String() {
	case "ETH_Family", "BTC_Family", "TRX_Family", "SOL_Family":
		return true
	}
	return false
}

// validateBlockchainNetwork accepts the canonical network names used internally.
// Values are lowercase — pair with LowercaseMiddleware on request bodies.
func validateBlockchainNetwork(fl validator.FieldLevel) bool {
	switch fl.Field().String() {
	case "ethereum", "bitcoin", "tron", "solana":
		return true
	}
	return false
}

// validateTxHash accepts a 64-character hex string with an optional 0x prefix.
// Covers both Ethereum (0x-prefixed) and Bitcoin/Tron (plain hex) tx IDs.
func validateTxHash(fl validator.FieldLevel) bool {
	matched, _ := regexp.MatchString(`^(0x)?[0-9a-fA-F]{64}$`, fl.Field().String())
	return matched
}

// phoneE164Pattern is the ITU-T E.164 shape: a leading `+`, a non-zero first
// digit, then 1-14 more digits (2-15 digits total). Covers every real country
// code plus national number length without hard-coding per-country rules.
var phoneE164Pattern = regexp.MustCompile(`^\+[1-9]\d{1,14}$`)

// validatePhoneE164 accepts phone numbers in E.164 format, e.g. "+14155551234".
// The leading "+" is mandatory. We deliberately do NOT validate country-code
// specifics (that's libphonenumber territory) — this is a cheap shape check
// that keeps the DB free of obviously-malformed numbers.
func validatePhoneE164(fl validator.FieldLevel) bool {
	return phoneE164Pattern.MatchString(fl.Field().String())
}

// validateOrderDirection accepts ASC and DESC in any case.
func validateOrderDirection(fl validator.FieldLevel) bool {
	switch strings.ToUpper(fl.Field().String()) {
	case "ASC", "DESC":
		return true
	}
	return false
}

// passwordComplexityValidator requires ≥8 chars with upper, lower, digit, and special.
func passwordComplexityValidator(fl validator.FieldLevel) bool {
	p := fl.Field().String()
	if len(p) < 8 {
		return false
	}
	lower, _ := regexp.MatchString(`[a-z]`, p)
	upper, _ := regexp.MatchString(`[A-Z]`, p)
	digit, _ := regexp.MatchString(`\d`, p)
	special, _ := regexp.MatchString(`[\W_]`, p)
	return lower && upper && digit && special
}

// identifierFormatValidator accepts strings that start with a letter, end with
// a letter or digit, and contain only letters, digits, and underscores.
// Minimum length 2 (must have at least a start and end character).
func identifierFormatValidator(fl validator.FieldLevel) bool {
	val, ok := fl.Field().Interface().(string)
	if !ok {
		return false
	}
	matched, _ := regexp.MatchString(`^[a-zA-Z][a-zA-Z0-9_]*[a-zA-Z0-9]$`, val)
	return matched
}
