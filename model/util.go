package model

// isAllAlphaNumeric returns true if the input string consists only of alphanumeric characters.
func isAllAlphaNumeric(s string) bool {
	for _, r := range s {
		if !(r >= '0' && r <= '9') && !(r >= 'A' && r <= 'Z') && !(r >= 'a' && r <= 'z') {
			return false
		}
	}
	return true
}

// isAllAlpha returns true if the input string consists only of alphabetic characters.
func isAllAlpha(s string) bool {
	for _, r := range s {
		if !(r >= 'A' && r <= 'Z') && !(r >= 'a' && r <= 'z') {
			return false
		}
	}
	return true
}

// isAllDigits returns true if the input string consists only of digits.
func isAllDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
