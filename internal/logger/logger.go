package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// New creates and returns a new Zap logger.
//
// What is Zap?
//   - Zap is a fast, structured logging library built by Uber.
//   - It supports log levels (info, error, debug, etc.).
//
// We use two modes:
//   - Development mode: Human-readable, colored output for your terminal.
//     Example: 2026-06-16T12:00:00  INFO  user created  {"id": 1}
//   - Production mode: JSON-formatted logs for log management tools.
//     Example: {"level":"info","msg":"user created","id":1}
//
// Why not just use fmt.Println?
//   - Zap is much faster (important in production).
//   - It supports log levels — you can filter by info, error, debug, etc.
//   - Structured logs can be easily parsed by tools like Grafana, ELK, etc.
func New() *zap.Logger {
	// We use the Development config for cleaner, readable terminal output.
	// To switch to JSON logs for production, change this to zap.NewProductionConfig().
	config := zap.NewDevelopmentConfig()

	// Disable stack traces for errors.
	// Stack traces are only useful for panics/fatal errors, not for
	// normal errors like "user not found". This keeps logs clean.
	config.DisableStacktrace = true

	// Use colored log levels (INFO in green, ERROR in red, etc.)
	config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder

	logger, err := config.Build()
	if err != nil {
		// If we can't create a logger, we panic because logging is essential.
		// panic() stops the program immediately — we can't run without logging.
		panic("failed to initialize logger: " + err.Error())
	}
	return logger
}

