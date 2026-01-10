package validators

import (
	"math/big"
	"strings"
)

// IBAN length by country
var ibanLengths = map[string]int{
	"AL": 28, "AD": 24, "AT": 20, "AZ": 28, "BH": 22, "BY": 28, "BE": 16,
	"BA": 20, "BR": 29, "BG": 22, "CR": 22, "HR": 21, "CY": 28, "CZ": 24,
	"DK": 18, "DO": 28, "TL": 23, "EE": 20, "FO": 18, "FI": 18, "FR": 27,
	"GE": 22, "DE": 22, "GI": 23, "GR": 27, "GL": 18, "GT": 28, "HU": 28,
	"IS": 26, "IQ": 23, "IE": 22, "IL": 23, "IT": 27, "JO": 30, "KZ": 20,
	"XK": 20, "KW": 30, "LV": 21, "LB": 28, "LI": 21, "LT": 20, "LU": 20,
	"MK": 19, "MT": 31, "MR": 27, "MU": 30, "MC": 27, "MD": 24, "ME": 22,
	"NL": 18, "NO": 15, "PK": 24, "PS": 29, "PL": 28, "PT": 25, "QA": 29,
	"RO": 24, "SM": 27, "SA": 24, "RS": 22, "SC": 31, "SK": 24, "SI": 19,
	"ES": 24, "SE": 24, "CH": 21, "TN": 24, "TR": 26, "UA": 29, "AE": 23,
	"GB": 22, "VA": 22, "VG": 24,
}

// ValidateIBAN validates an International Bank Account Number
func ValidateIBAN(iban string) bool {
	// Remove spaces and convert to uppercase
	cleaned := strings.ToUpper(strings.ReplaceAll(iban, " ", ""))

	if len(cleaned) < 15 || len(cleaned) > 34 {
		return false
	}

	// Extract country code
	countryCode := cleaned[:2]

	// Check if country code is valid and length matches
	expectedLen, ok := ibanLengths[countryCode]
	if !ok {
		return false
	}
	if len(cleaned) != expectedLen {
		return false
	}

	// Validate checksum using MOD 97 algorithm
	return validateIBANChecksum(cleaned)
}

// validateIBANChecksum validates IBAN checksum using MOD 97
func validateIBANChecksum(iban string) bool {
	// Move first 4 characters to the end
	rearranged := iban[4:] + iban[:4]

	// Convert letters to numbers (A=10, B=11, ..., Z=35)
	var numericString string
	for _, r := range rearranged {
		if r >= '0' && r <= '9' {
			numericString += string(r)
		} else if r >= 'A' && r <= 'Z' {
			numericString += string('0' + (r - 'A' + 10))
		} else {
			return false
		}
	}

	// Calculate MOD 97
	num := new(big.Int)
	num.SetString(numericString, 10)
	mod := new(big.Int)
	mod.Mod(num, big.NewInt(97))

	return mod.Cmp(big.NewInt(1)) == 0
}

// ValidateUSSSN validates a US Social Security Number
// Format: XXX-XX-XXXX
func ValidateUSSSN(ssn string) bool {
	// Remove hyphens
	cleaned := ""
	for _, r := range ssn {
		if r >= '0' && r <= '9' {
			cleaned += string(r)
		}
	}

	if len(cleaned) != 9 {
		return false
	}

	// Area number (first 3 digits) cannot be 000, 666, or 900-999
	area := cleaned[:3]
	if area == "000" || area == "666" {
		return false
	}
	if area >= "900" && area <= "999" {
		return false
	}

	// Group number (middle 2 digits) cannot be 00
	if cleaned[3:5] == "00" {
		return false
	}

	// Serial number (last 4 digits) cannot be 0000
	if cleaned[5:9] == "0000" {
		return false
	}

	return true
}
