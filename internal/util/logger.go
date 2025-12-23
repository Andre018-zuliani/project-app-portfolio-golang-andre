package util

import (
	"go.uber.org/zap"
)

// NewLogger creates and returns a new Zap logger instance
func NewLogger() *zap.Logger {
	// Create production logger for better performance
	logger, err := zap.NewProduction()
	if err != nil {
		// Fallback to no-op logger if production logger fails
		return zap.NewNop()
	}
	return logger
}

// NewDevelopmentLogger creates a development logger with more verbose output
func NewDevelopmentLogger() *zap.Logger {
	logger, err := zap.NewDevelopment()
	if err != nil {
		return zap.NewNop()
	}
	return logger
}
