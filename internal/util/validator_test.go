package util

import (
	"testing"

	"project-app-portfolio-golang-andre/internal/dto"
)

func TestValidator_Validate_Success(t *testing.T) {
	v := NewValidator()
	req := dto.ContactRequest{
		Name: "John",
		Email: "john@example.com",
		Subject: "Hello",
		Message: "Test message",
	}
	if err := v.Validate(req); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestValidator_Validate_ErrorMessages(t *testing.T) {
	v := NewValidator()
	req := dto.ContactRequest{}
	if err := v.Validate(req); err == nil {
		t.Fatal("expected validation error, got nil")
	}
}
