package validators

import "testing"

func TestValidateLuhn(t *testing.T) {
	tests := []struct {
		name     string
		number   string
		expected bool
	}{
		// Test card numbers (not real cards)
		{"Valid Visa test", "4111111111111111", true},
		{"Valid Mastercard test", "5500000000000004", true},
		{"Valid Amex test", "340000000000009", true},
		{"Invalid checksum", "4111111111111112", false},
		{"Too short", "411111111111", false},
		{"With dashes", "4111-1111-1111-1111", true},
		{"With spaces", "4111 1111 1111 1111", true},
		{"All zeros", "0000000000000000", true}, // Technically valid Luhn
		{"Random invalid", "1234567890123456", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateLuhn(tt.number)
			if result != tt.expected {
				t.Errorf("ValidateLuhn(%s) = %v, expected %v", tt.number, result, tt.expected)
			}
		})
	}
}

func TestGetCardType(t *testing.T) {
	tests := []struct {
		name     string
		number   string
		expected string
	}{
		{"Visa", "4111111111111111", "VISA"},
		{"Mastercard 51", "5100000000000000", "MASTERCARD"},
		{"Mastercard 55", "5500000000000004", "MASTERCARD"},
		{"Amex 34", "340000000000009", "AMEX"},
		{"Amex 37", "370000000000002", "AMEX"},
		{"Discover", "6011000000000004", "DISCOVER"},
		{"Unknown short", "123456", "UNKNOWN"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetCardType(tt.number)
			if result != tt.expected {
				t.Errorf("GetCardType(%s) = %v, expected %v", tt.number, result, tt.expected)
			}
		})
	}
}
