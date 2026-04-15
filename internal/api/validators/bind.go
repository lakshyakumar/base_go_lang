package validators

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-playground/validator/v10"
)

// ErrInvalidJSON is returned by BindAndValidate when the request body cannot
// be decoded as JSON. Handlers can use errors.Is to return 400 to the client.
var ErrInvalidJSON = errors.New("request body must be valid JSON")

// FieldError describes a single field-level validation failure.
type FieldError struct {
	Field   string `json:"field"`
	Tag     string `json:"tag"`
	Message string `json:"message"`
}

// ValidationErrors is returned by BindAndValidate when struct validation fails.
// It implements error and can be type-asserted by handlers to return per-field
// details to the client.
type ValidationErrors []FieldError

func (e ValidationErrors) Error() string {
	return fmt.Sprintf("validation failed on %d field(s)", len(e))
}

// BindAndValidate decodes the JSON request body into v and validates all struct
// tags. Possible return values:
//   - nil                 — body decoded and all fields valid
//   - ErrInvalidJSON      — body is not valid JSON
//   - ValidationErrors    — one or more fields failed validation
func BindAndValidate(r *http.Request, v interface{}) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return ErrInvalidJSON
	}
	if err := V.Struct(v); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			return toValidationErrors(ve)
		}
		return err
	}
	return nil
}

// ValidateStruct validates an already-decoded struct. Use this when the struct
// is populated from something other than a request body (e.g. query params).
func ValidateStruct(v interface{}) error {
	if err := V.Struct(v); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			return toValidationErrors(ve)
		}
		return err
	}
	return nil
}

func toValidationErrors(ve validator.ValidationErrors) ValidationErrors {
	out := make(ValidationErrors, len(ve))
	for i, fe := range ve {
		out[i] = FieldError{
			Field:   fe.Field(),
			Tag:     fe.Tag(),
			Message: humanMessage(fe),
		}
	}
	return out
}

func humanMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", fe.Field())
	case "email":
		return fmt.Sprintf("%s must be a valid email address", fe.Field())
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", fe.Field(), fe.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s characters", fe.Field(), fe.Param())
	case "len":
		return fmt.Sprintf("%s must be exactly %s characters", fe.Field(), fe.Param())
	case "alpha":
		return fmt.Sprintf("%s must contain only letters", fe.Field())
	case "alphanum":
		return fmt.Sprintf("%s must contain only letters and digits", fe.Field())
	case "numeric":
		return fmt.Sprintf("%s must contain only digits", fe.Field())
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", fe.Field(), fe.Param())
	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID", fe.Field())
	case "currency_code":
		return fmt.Sprintf("%s must be one of: USDC, USDT, BTC, ETH, SOL", fe.Field())
	case "blockchain_family":
		return fmt.Sprintf("%s must be one of: ETH_Family, BTC_Family, TRX_Family, SOL_Family", fe.Field())
	case "blockchain_network":
		return fmt.Sprintf("%s must be one of: ethereum, bitcoin, tron, solana", fe.Field())
	case "tx_hash":
		return fmt.Sprintf("%s must be a valid 64-character hex transaction hash (0x prefix optional)", fe.Field())
	case "password_complexity":
		return fmt.Sprintf("%s must be at least 8 characters and include uppercase, lowercase, digit, and special character", fe.Field())
	case "phone_e164":
		return fmt.Sprintf("%s must be in E.164 format, e.g. +14155551234", fe.Field())
	case "identifier_format":
		return fmt.Sprintf("%s must start with a letter, end with a letter or digit, and contain only letters, digits, and underscores", fe.Field())
	case "order_direction":
		return fmt.Sprintf("%s must be ASC or DESC", fe.Field())
	default:
		return fmt.Sprintf("%s failed %s validation", fe.Field(), fe.Tag())
	}
}
