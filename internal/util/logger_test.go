package util

import (
	"testing"
)

func TestNewLogger(t *testing.T) {
	logger := NewLogger()
	if logger == nil {
		t.Fatal("expected non-nil logger")
	}
	defer logger.Sync()

	// Test basic logging doesn't panic
	logger.Info("test message")
	logger.Error("test error")
}
