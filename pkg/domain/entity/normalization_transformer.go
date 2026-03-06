package entity

import (
	"strings"
	"unicode"

	"github.com/abhipray-cpu/morpheus/pkg/domain/valueobject"
)

// capitalize returns a string with the first letter capitalized and rest lowercase
func capitalize(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToUpper(string(s[0])) + strings.ToLower(s[1:])
}

// ============================================================================
// NormalizePhone Transformer
// ============================================================================

// NormalizePhoneTransformer normalizes phone numbers by removing formatting
type NormalizePhoneTransformer struct{}

func NewNormalizePhoneTransformer() *NormalizePhoneTransformer {
	return &NormalizePhoneTransformer{}
}

// Name returns the transformer name
func (t *NormalizePhoneTransformer) Name() string {
	return "normalize_phone"
}

// Version returns the transformer version
func (t *NormalizePhoneTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *NormalizePhoneTransformer) Description() string {
	return "Normalizes phone number by removing formatting"
}

// Category returns the transformer category
func (t *NormalizePhoneTransformer) Category() string {
	return "normalization"
}

// Validate checks if the input is valid for this transformer
func (t *NormalizePhoneTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be string")
	}

	return nil
}

// Transform applies the transformation
func (t *NormalizePhoneTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	str, ok := input.(string)
	if !ok {
		return nil, valueobject.NewValidationError("input must be string")
	}

	// Remove all non-digit and non-+ characters
	digits := strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) || r == '+' {
			return r
		}
		return -1
	}, str)

	// If empty result, return original string
	if len(digits) == 0 {
		return str, nil
	}

	// If it starts with 1 and has 11 digits, add + prefix
	if len(digits) == 11 && strings.HasPrefix(digits, "1") {
		digits = "+" + digits
	}

	return digits, nil
}

// ============================================================================
// NormalizeEmail Transformer
// ============================================================================

// NormalizeEmailTransformer normalizes email addresses
type NormalizeEmailTransformer struct{}

func NewNormalizeEmailTransformer() *NormalizeEmailTransformer {
	return &NormalizeEmailTransformer{}
}

// Name returns the transformer name
func (t *NormalizeEmailTransformer) Name() string {
	return "normalize_email"
}

// Version returns the transformer version
func (t *NormalizeEmailTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *NormalizeEmailTransformer) Description() string {
	return "Normalizes email address format"
}

// Category returns the transformer category
func (t *NormalizeEmailTransformer) Category() string {
	return "normalization"
}

// Validate checks if the input is valid for this transformer
func (t *NormalizeEmailTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be string")
	}

	return nil
}

// Transform applies the transformation
func (t *NormalizeEmailTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	str, ok := input.(string)
	if !ok {
		return nil, valueobject.NewValidationError("input must be string")
	}

	// Split into local and domain parts
	parts := strings.Split(str, "@")
	if len(parts) != 2 {
		return str, nil // Return as-is if not valid email format
	}

	localPart := strings.ToLower(parts[0])
	domainPart := strings.ToLower(parts[1])

	// Special handling for Gmail: remove dots and ignore + tags
	if strings.Contains(domainPart, "gmail.com") {
		localPart = strings.ReplaceAll(localPart, ".", "")
		if plusIndex := strings.Index(localPart, "+"); plusIndex != -1 {
			localPart = localPart[:plusIndex]
		}
	}

	return localPart + "@" + domainPart, nil
}

// ============================================================================
// NormalizeName Transformer
// ============================================================================

// NormalizeNameTransformer normalizes names by capitalizing words
type NormalizeNameTransformer struct{}

func NewNormalizeNameTransformer() *NormalizeNameTransformer {
	return &NormalizeNameTransformer{}
}

// Name returns the transformer name
func (t *NormalizeNameTransformer) Name() string {
	return "normalize_name"
}

// Version returns the transformer version
func (t *NormalizeNameTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *NormalizeNameTransformer) Description() string {
	return "Normalizes name by capitalizing words"
}

// Category returns the transformer category
func (t *NormalizeNameTransformer) Category() string {
	return "normalization"
}

// Validate checks if the input is valid for this transformer
func (t *NormalizeNameTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be string")
	}

	return nil
}

// Transform applies the transformation
func (t *NormalizeNameTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	str, ok := input.(string)
	if !ok {
		return nil, valueobject.NewValidationError("input must be string")
	}

	if str == "" {
		return "", nil
	}

	// Split into words and capitalize each
	words := strings.Fields(str)
	for i, word := range words {
		if word == "" {
			continue
		}
		// Handle hyphenated names
		subWords := strings.Split(word, "-")
		for j, subWord := range subWords {
			subWords[j] = capitalize(subWord)
		}
		words[i] = strings.Join(subWords, "-")
	}

	return strings.Join(words, " "), nil
}

// ============================================================================
// NormalizeAddress Transformer
// ============================================================================

// NormalizeAddressTransformer normalizes addresses
type NormalizeAddressTransformer struct{}

func NewNormalizeAddressTransformer() *NormalizeAddressTransformer {
	return &NormalizeAddressTransformer{}
}

// Name returns the transformer name
func (t *NormalizeAddressTransformer) Name() string {
	return "normalize_address"
}

// Version returns the transformer version
func (t *NormalizeAddressTransformer) Version() string {
	return "1.0.0"
}

// Description returns transformer description
func (t *NormalizeAddressTransformer) Description() string {
	return "Normalizes address format"
}

// Category returns the transformer category
func (t *NormalizeAddressTransformer) Category() string {
	return "normalization"
}

// Validate checks if the input is valid for this transformer
func (t *NormalizeAddressTransformer) Validate(input any) error {
	if input == nil {
		return valueobject.NewValidationError("input cannot be nil")
	}

	_, ok := input.(string)
	if !ok {
		return valueobject.NewValidationError("input must be string")
	}

	return nil
}

// Transform applies the transformation
func (t *NormalizeAddressTransformer) Transform(ctx *TransformContext, input any) (any, error) {
	str, ok := input.(string)
	if !ok {
		return nil, valueobject.NewValidationError("input must be string")
	}

	if str == "" {
		return "", nil
	}

	// Common street suffixes to standardize
	suffixes := map[string]string{
		"st":   "St",
		"st.":  "St",
		"ave":  "Ave",
		"ave.": "Ave",
		"rd":   "Rd",
		"rd.":  "Rd",
		"blvd": "Blvd",
		"dr":   "Dr",
		"dr.":  "Dr",
		"ln":   "Ln",
		"ln.":  "Ln",
		"ct":   "Ct",
		"ct.":  "Ct",
		"pl":   "Pl",
		"pl.":  "Pl",
		"n":    "N",
		"s":    "S",
		"e":    "E",
		"w":    "W",
		"ne":   "NE",
		"nw":   "NW",
		"se":   "SE",
		"sw":   "SW",
	}

	words := strings.Fields(str)
	for i, word := range words {
		lowerWord := strings.ToLower(word)
		if suffix, exists := suffixes[lowerWord]; exists {
			words[i] = suffix
		} else {
			// Capitalize regular words
			words[i] = capitalize(lowerWord)
		}
	}

	return strings.Join(words, " "), nil
}
