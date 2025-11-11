package service

import (
	"fmt"
	"unicode"
)

type Service struct{}

// NewService creates a new Service.
func NewService() *Service { return &Service{} }

// Validate checks the name and returns (ok, errMsg).
// ok == true => first letter in A-M (accept)
// ok == false => either invalid or first letter N-Z (reject)
func (s *Service) Validate(name string) (bool, string) {
	if len(name) == 0 {
		return false, "Invalid Input"
	}

	runes := []rune(name)
	first := runes[0]
	if !unicode.IsLetter(first) {
		return false, "Invalid Input"
	}

	first = unicode.ToUpper(first)
	if first >= 'A' && first <= 'M' {
		return true, ""
	}
	return false, "Invalid Input"
}

// Greet builds the greeting message for a valid name.
func (s *Service) Greet(name string) (string, error) {
	if len(name) == 0 {
		return "", fmt.Errorf("empty name")
	}
	return fmt.Sprintf("Hello %s", name), nil
}
