package service

import "context"

// EmailService sends transactional emails.
// The concrete implementation uses SMTP; the interface exists so tests can stub it.
type EmailService interface {
	// VerifySMTP dials the SMTP server and authenticates. Call once at startup
	// to fail fast if credentials are wrong.
	VerifySMTP() error

	// SendPasswordResetEmail delivers a password-reset token to the given address.
	// TODO: replace rawToken in body with a full reset link once frontend URL is set.
	SendPasswordResetEmail(ctx context.Context, to, rawToken string) error

	// SendEmailVerificationEmail delivers an email-verification token to the given address.
	SendEmailVerificationEmail(ctx context.Context, to, rawToken string) error

	// SendLoginOTPEmail delivers a 6-digit login OTP to the given address.
	SendLoginOTPEmail(ctx context.Context, to, otp string) error
}
