package service

import (
	"context"
	"fmt"

	"github.com/base_go_lang/backend/config"
	"github.com/base_go_lang/backend/pkg/logger"
	mail "github.com/wneessen/go-mail"
)

type emailServiceImpl struct {
	host     string
	port     int
	user     string
	password string
	from     string
	appURL   string
}

// NewEmailService returns an EmailService backed by the given SMTP config.
// appURL is the public backend base URL used to construct links in emails.
func NewEmailService(cfg config.SMTPConfig, appURL string) EmailService {
	return &emailServiceImpl{
		host:     cfg.Host,
		port:     cfg.Port,
		user:     cfg.User,
		password: cfg.Password,
		from:     cfg.From,
		appURL:   appURL,
	}
}

// Name satisfies InitializableService.
func (s *emailServiceImpl) Name() string { return EMAIL_SERVICE }

// Init satisfies InitializableService. No cross-service dependencies.
func (s *emailServiceImpl) Init(_ *ServiceRegistry) {}

// VerifySMTP dials the SMTP server and authenticates.
// Returns an error if any step fails — call once at startup to fail fast.
func (s *emailServiceImpl) VerifySMTP() error {
	client, err := s.newClient()
	if err != nil {
		return fmt.Errorf("emailServiceImpl -> VerifySMTP: %w", err)
	}
	defer client.Close()

	// Actually dial the server to verify credentials work.
	if err := client.DialWithContext(context.Background()); err != nil {
		return fmt.Errorf("emailServiceImpl -> VerifySMTP: dial failed: %w", err)
	}
	_ = client.Reset()
	_ = client.Close()

	logger.Log.Infof("emailServiceImpl -> VerifySMTP: connected and authenticated to %s:%d", s.host, s.port)
	return nil
}

func (s *emailServiceImpl) SendPasswordResetEmail(_ context.Context, to, rawToken string) error {
	resetLink := fmt.Sprintf("%s/auth/reset-password?token=%s", s.appURL, rawToken)
	subject := "Reset your base_go_lang password"
	html := fmt.Sprintf(`<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; color: #333; max-width: 600px; margin: 0 auto; padding: 20px;">
  <h2 style="color: #1a1a2e;">base_go_lang</h2>
  <p>Hi,</p>
  <p>We received a request to reset your password. Click the button below to set a new password:</p>
  <p style="text-align: center; margin: 30px 0;">
    <a href="%s" style="background-color: #1a1a2e; color: #ffffff; padding: 12px 32px; text-decoration: none; border-radius: 6px; font-weight: bold; display: inline-block;">Reset Password</a>
  </p>
  <p style="font-size: 13px; color: #666;">If the button doesn't work, copy and paste this link into your browser:<br>
    <a href="%s" style="color: #1a1a2e;">%s</a>
  </p>
  <p style="font-size: 13px; color: #666;">This link expires in 30 minutes. If you did not request this, please ignore this email.</p>
  <hr style="border: none; border-top: 1px solid #eee; margin: 30px 0;">
  <p style="font-size: 12px; color: #999;">&mdash; base_go_lang Team</p>
</body>
</html>`, resetLink, resetLink, resetLink)

	if err := s.sendHTML(to, subject, html); err != nil {
		logger.Log.Errorf("emailServiceImpl -> SendPasswordResetEmail: %v", err)
		return fmt.Errorf("emailServiceImpl -> SendPasswordResetEmail: %w", err)
	}
	logger.Log.Infof("emailServiceImpl -> SendPasswordResetEmail: sent to %s", to)
	return nil
}

func (s *emailServiceImpl) SendEmailVerificationEmail(_ context.Context, to, rawToken string) error {
	verifyLink := fmt.Sprintf("%s/auth/verify-email/%s", s.appURL, rawToken)
	subject := "Verify your base_go_lang email"
	html := fmt.Sprintf(`<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; color: #333; max-width: 600px; margin: 0 auto; padding: 20px;">
  <h2 style="color: #1a1a2e;">base_go_lang</h2>
  <p>Hi,</p>
  <p>Welcome to base_go_lang! Please verify your email address by clicking the button below:</p>
  <p style="text-align: center; margin: 30px 0;">
    <a href="%s" style="background-color: #1a1a2e; color: #ffffff; padding: 12px 32px; text-decoration: none; border-radius: 6px; font-weight: bold; display: inline-block;">Verify Email</a>
  </p>
  <p style="font-size: 13px; color: #666;">If the button doesn't work, copy and paste this link into your browser:<br>
    <a href="%s" style="color: #1a1a2e;">%s</a>
  </p>
  <p style="font-size: 13px; color: #666;">This link expires in 30 minutes.</p>
  <hr style="border: none; border-top: 1px solid #eee; margin: 30px 0;">
  <p style="font-size: 12px; color: #999;">&mdash; base_go_lang Team</p>
</body>
</html>`, verifyLink, verifyLink, verifyLink)

	if err := s.sendHTML(to, subject, html); err != nil {
		logger.Log.Errorf("emailServiceImpl -> SendEmailVerificationEmail: %v", err)
		return fmt.Errorf("emailServiceImpl -> SendEmailVerificationEmail: %w", err)
	}
	logger.Log.Infof("emailServiceImpl -> SendEmailVerificationEmail: sent to %s", to)
	return nil
}

func (s *emailServiceImpl) SendLoginOTPEmail(_ context.Context, to, otp string) error {
	subject := "Your base_go_lang login code"
	html := fmt.Sprintf(`<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; color: #333; max-width: 600px; margin: 0 auto; padding: 20px;">
  <h2 style="color: #1a1a2e;">base_go_lang</h2>
  <p>Hi,</p>
  <p>Your login verification code is:</p>
  <p style="text-align: center; margin: 30px 0;">
    <span style="font-size: 32px; font-weight: bold; letter-spacing: 8px; color: #1a1a2e; background-color: #f4f4f4; padding: 16px 32px; border-radius: 8px; display: inline-block;">%s</span>
  </p>
  <p style="font-size: 13px; color: #666;">This code expires in 5 minutes. If you did not attempt to log in, please ignore this email.</p>
  <hr style="border: none; border-top: 1px solid #eee; margin: 30px 0;">
  <p style="font-size: 12px; color: #999;">&mdash; base_go_lang Team</p>
</body>
</html>`, otp)

	if err := s.sendHTML(to, subject, html); err != nil {
		logger.Log.Errorf("emailServiceImpl -> SendLoginOTPEmail: %v", err)
		return fmt.Errorf("emailServiceImpl -> SendLoginOTPEmail: %w", err)
	}
	logger.Log.Infof("emailServiceImpl -> SendLoginOTPEmail: sent to %s", to)
	return nil
}

// newClient creates a go-mail client with STARTTLS and LOGIN auth.
func (s *emailServiceImpl) newClient() (*mail.Client, error) {
	client, err := mail.NewClient(s.host,
		mail.WithPort(s.port),
		mail.WithSMTPAuth(mail.SMTPAuthLogin),
		mail.WithUsername(s.user),
		mail.WithPassword(s.password),
		mail.WithTLSPolicy(mail.TLSMandatory),
	)
	if err != nil {
		return nil, fmt.Errorf("newClient: create: %w", err)
	}
	return client, nil
}

// sendHTML builds an HTML message and delivers it via a fresh SMTP connection.
func (s *emailServiceImpl) sendHTML(to, subject, htmlBody string) error {
	msg := mail.NewMsg()
	if err := msg.From(s.from); err != nil {
		return fmt.Errorf("sendHTML: from: %w", err)
	}
	if err := msg.To(to); err != nil {
		return fmt.Errorf("sendHTML: to: %w", err)
	}
	msg.Subject(subject)
	msg.SetBodyString(mail.TypeTextHTML, htmlBody)

	client, err := s.newClient()
	if err != nil {
		return fmt.Errorf("sendHTML: %w", err)
	}
	defer client.Close()

	if err := client.DialAndSend(msg); err != nil {
		return fmt.Errorf("sendHTML: dial and send: %w", err)
	}
	return nil
}
