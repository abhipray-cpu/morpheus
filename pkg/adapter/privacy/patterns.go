// pkg/adapter/privacy/patterns.go
package privacy

import "regexp"

// Patterns holds all compiled regex patterns for PII detection
type Patterns struct {
	EmailPattern      *regexp.Regexp
	PhonePattern      *regexp.Regexp
	CreditCardPattern *regexp.Regexp
	SSNPattern        *regexp.Regexp
	PassportPattern   *regexp.Regexp
	IPv4Pattern       *regexp.Regexp
	IPv6Pattern       *regexp.Regexp
}

// NewPatterns creates and compiles all PII detection patterns
func NewPatterns() *Patterns {
	return &Patterns{
		// Email pattern: matches standard email formats
		EmailPattern: regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`),

		// Phone patterns: matches US and international phone numbers
		// Formats: (555) 123-4567, 555-123-4567, +1-555-123-4567, +1 555 123 4567
		PhonePattern: regexp.MustCompile(`(?:\+?1[-.\s]?)?\(?([0-9]{3})\)?[-.\s]?([0-9]{3})[-.\s]?([0-9]{4})`),

		// Credit card pattern: 13-19 digit numbers, with optional spaces/dashes
		// Matches: 4532 1234 5678 9010, 4532-1234-5678-9010, 4532123456789010
		CreditCardPattern: regexp.MustCompile(`[0-9]{4}[\s-]?[0-9]{4}[\s-]?[0-9]{4}[\s-]?[0-9]{3,7}`),

		// SSN pattern: matches 123-45-6789 or 123456789
		// We validate range separately in ValidateSSN function
		SSNPattern: regexp.MustCompile(`[0-9]{3}-?[0-9]{2}-?[0-9]{4}`),

		// Passport pattern: letter(s) followed by 6-9 digits
		PassportPattern: regexp.MustCompile(`[A-Z]{1,2}[0-9]{6,9}`),

		// IPv4 pattern: 4 octets of 0-255
		IPv4Pattern: regexp.MustCompile(`\b(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\b`),

		// IPv6 pattern: full and compressed formats
		IPv6Pattern: regexp.MustCompile(`(?:[0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}|(?:[0-9a-fA-F]{1,4}:){1,7}:|(?:[0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}`),
	}
}

// ValidateCreditCard uses Luhn algorithm to validate credit card numbers
func ValidateCreditCard(cardNumber string) bool {
	// Remove spaces and dashes
	cleaned := ""
	for _, ch := range cardNumber {
		if ch >= '0' && ch <= '9' {
			cleaned += string(ch)
		}
	}

	// Must be 13-19 digits
	if len(cleaned) < 13 || len(cleaned) > 19 {
		return false
	}

	// Apply Luhn algorithm
	sum := 0
	alternate := false

	for i := len(cleaned) - 1; i >= 0; i-- {
		digit := int(cleaned[i] - '0')

		if alternate {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}

		sum += digit
		alternate = !alternate
	}

	return sum%10 == 0
}

// ValidateSSN validates SSN format and rules
func ValidateSSN(ssn string) bool {
	// Remove dashes
	cleaned := ""
	for _, ch := range ssn {
		if ch >= '0' && ch <= '9' {
			cleaned += string(ch)
		}
	}

	// Must be exactly 9 digits
	if len(cleaned) != 9 {
		return false
	}

	// First 3 digits cannot be 000, 666, or 900-999
	firstThree := cleaned[:3]
	if firstThree == "000" || firstThree == "666" {
		return false
	}
	if firstThree >= "900" {
		return false
	}

	// Middle 2 digits cannot be 00
	if cleaned[3:5] == "00" {
		return false
	}

	// Last 4 digits cannot be 0000
	if cleaned[5:9] == "0000" {
		return false
	}

	// Additional check: SSNs typically have low area numbers (typically < 900)
	// and middle groups (typically < 99) - but we've already checked these above

	return true
}

// ValidateIPv4 validates IPv4 address format (already done by regex, but explicit validation available)
func ValidateIPv4(ip string) bool {
	parts := make([]int, 0, 4)
	currentNum := 0
	dotCount := 0

	for _, ch := range ip {
		if ch >= '0' && ch <= '9' {
			currentNum = currentNum*10 + int(ch-'0')
		} else if ch == '.' {
			if currentNum > 255 {
				return false
			}
			parts = append(parts, currentNum)
			currentNum = 0
			dotCount++
		} else {
			return false
		}
	}

	parts = append(parts, currentNum)
	return dotCount == 3 && len(parts) == 4 && currentNum <= 255
}
