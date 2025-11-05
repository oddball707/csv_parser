package model

import "testing"

func TestIsAllAlphaNumeric(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"abc123", true},
		{"ABCdef456", true},
		{"", true},
		{"abc-123", false},
		{"abc 123", false},
		{"abc_123", false},
		{"!@#", false},
	}

	for _, tt := range tests {
		if got := isAllAlphaNumeric(tt.input); got != tt.expected {
			t.Errorf("isAllAlphaNumeric(%q) = %v; want %v", tt.input, got, tt.expected)
		}
	}
}

func TestIsAllAlpha(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"abc", true},
		{"ABCdef", true},
		{"", true},
		{"abc123", false},
		{"abc def", false},
		{"abc-def", false},
		{"123", false},
		{"!@#", false},
	}

	for _, tt := range tests {
		if got := isAllAlpha(tt.input); got != tt.expected {
			t.Errorf("isAllAlpha(%q) = %v; want %v", tt.input, got, tt.expected)
		}
	}
}

func TestIsAllDigits(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"123456", true},
		{"0", true},
		{"", true},
		{"123a", false},
		{"12 34", false},
		{"12-34", false},
		{"abc", false},
		{"!@#", false},
	}

	for _, tt := range tests {
		if got := isAllDigits(tt.input); got != tt.expected {
			t.Errorf("isAllDigits(%q) = %v; want %v", tt.input, got, tt.expected)
		}
	}
}
