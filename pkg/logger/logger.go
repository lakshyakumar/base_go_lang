package logger

import (
	"io"
	"os"

	"github.com/getsentry/sentry-go"
	log "github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

var Log *log.Logger
var SentryConfigured = false

// SentryHook forwards Error/Fatal/Panic log entries to Sentry.
type SentryHook struct{}

func (h *SentryHook) Levels() []log.Level {
	return []log.Level{log.PanicLevel, log.FatalLevel, log.ErrorLevel}
}

func (h *SentryHook) Fire(entry *log.Entry) error {
	sentry.WithScope(func(scope *sentry.Scope) {
		scope.SetTags(map[string]string{"logger": "logrus"})
		for key, value := range entry.Data {
			scope.SetExtra(key, value)
		}
		if entry.Level == log.ErrorLevel {
			sentry.CaptureMessage(entry.Message)
		} else if entry.Level == log.PanicLevel || entry.Level == log.FatalLevel {
			if err, ok := entry.Data["error"].(error); ok {
				sentry.CaptureException(err)
			} else {
				sentry.CaptureMessage(entry.Message)
			}
		}
	})
	return nil
}

// configureOutput sets the log output to stdout only, or stdout + rotating
// file when LOG_FILE env var is set.
func configureOutput() {
	logFile := os.Getenv("LOG_FILE")
	if logFile == "" {
		Log.SetOutput(os.Stdout)
		return
	}

	roller := &lumberjack.Logger{
		Filename:   logFile,
		MaxSize:    1000, // megabytes
		MaxBackups: 3,
		MaxAge:     28, // days
		Compress:   true,
	}
	Log.SetOutput(io.MultiWriter(os.Stdout, roller))
}

// setDefaultLevel sets Info in production, Debug everywhere else.
func setDefaultLevel(isProduction bool) {
	if isProduction {
		Log.SetLevel(log.InfoLevel)
	} else {
		Log.SetLevel(log.DebugLevel)
	}
}

func init() {
	Log = log.New()
	configureOutput()

	// SERVER=PRODUCTION → production mode.
	server := os.Getenv("SERVER")
	isProduction := server == "PRODUCTION"

	// LOG_LEVEL always takes precedence when set.
	// Supported: trace, debug, info, warn, error, fatal, panic
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel != "" {
		level, err := log.ParseLevel(logLevel)
		if err != nil {
			Log.Warnf("invalid LOG_LEVEL '%s', falling back to default", logLevel)
			setDefaultLevel(isProduction)
		} else {
			Log.SetLevel(level)
		}
	} else {
		setDefaultLevel(isProduction)
	}

	Log.SetFormatter(&log.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: "2006-01-02 15:04:05",
	})
}

// ConfigureSentry initialises the Sentry SDK and attaches the hook so that
// Error/Fatal/Panic entries are forwarded automatically.
func ConfigureSentry(dsn string) error {
	if err := sentry.Init(sentry.ClientOptions{Dsn: dsn}); err != nil {
		Log.Errorf("failed to configure sentry: %v", err)
		return err
	}
	Log.AddHook(&SentryHook{})
	SentryConfigured = true
	return nil
}
