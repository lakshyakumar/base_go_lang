package logger

import (
	"context"

	log "github.com/sirupsen/logrus"
)

// contextKey is unexported to avoid collisions with other packages.
type contextKey string

const requestIDKey contextKey = "requestId"

// WithRequestID returns a new context carrying the given request ID.
// Use this in middleware to propagate the ID into service and repo layers.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

// FromContext returns a logrus Entry with the request ID field attached.
// Falls back to the plain logger if no request ID is in the context.
//
//	logger.FromContext(ctx).Errorf("something failed: %v", err)
func FromContext(ctx context.Context) *log.Entry {
	if ctx == nil {
		return log.NewEntry(Log)
	}
	if id, ok := ctx.Value(requestIDKey).(string); ok && id != "" {
		return Log.WithField("requestId", id)
	}
	return log.NewEntry(Log)
}
