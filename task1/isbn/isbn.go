// Package isbn provides functions for cleaning, validating, and computing
// check digits for 10-digit ISBN numbers.
package isbn

import "strings"

// Clean removes hyphens and spaces from an ISBN string.
func Clean(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '-' && s[i] != ' ' {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func digitValue(c byte, allowX bool) (int, bool) {
	if c >= '0' && c <= '9' {
		return int(c - '0'), true
	}
	if allowX && (c == 'X' || c == 'x') {
		return 10, true
	}
	return 0, false
}

// Valid10 reports whether s is a valid 10-character ISBN-10 string.
func Valid10(s string) bool {
	cleaned := Clean(s)
	if len(cleaned) != 10 {
		return false
	}

	sum := 0
	for i := 0; i < 10; i++ {
		val, ok := digitValue(cleaned[i], i == 9)
		if !ok {
			return false
		}
		sum += (10 - i) * val
	}
	return sum%11 == 0
}

// CheckDigit calculates the ISBN-10 check character ('0'-'9' or 'X')
// for a 9-digit ISBN prefix.
func CheckDigit(first9 string) (byte, bool) {
	cleaned := Clean(first9)
	if len(cleaned) != 9 {
		return 0, false
	}

	sum := 0
	for i := 0; i < 9; i++ {
		val, ok := digitValue(cleaned[i], false)
		if !ok {
			return 0, false
		}
		sum += (10 - i) * val
	}

	rem := (11 - (sum % 11)) % 11
	if rem == 10 {
		return 'X', true
	}
	return byte('0' + rem), true
}