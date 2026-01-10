package validators

import (
	"regexp"
	"strconv"
)

var (
	rrnPattern = regexp.MustCompile(`^\d{6}-?\d{7}$`)
	// Weight values for RRN checksum calculation
	rrnWeights = []int{2, 3, 4, 5, 6, 7, 8, 9, 2, 3, 4, 5}
)

// ValidateKoreanRRN validates a Korean Resident Registration Number
// Format: YYMMDD-GNNNNNN (G: gender digit, N: numbers)
// Returns true if the RRN is valid
func ValidateKoreanRRN(rrn string) bool {
	// Remove hyphen if present
	cleaned := ""
	for _, r := range rrn {
		if r >= '0' && r <= '9' {
			cleaned += string(r)
		}
	}

	if len(cleaned) != 13 {
		return false
	}

	// Validate date part (YYMMDD)
	if !validateRRNDate(cleaned[:6], cleaned[6]) {
		return false
	}

	// Validate gender digit (7th digit)
	genderDigit := int(cleaned[6] - '0')
	if genderDigit < 1 || genderDigit > 8 {
		return false
	}

	// Calculate checksum
	return validateRRNChecksum(cleaned)
}

// validateRRNDate validates the date portion of RRN
func validateRRNDate(dateStr string, genderByte byte) bool {
	year, _ := strconv.Atoi(dateStr[0:2])
	month, _ := strconv.Atoi(dateStr[2:4])
	day, _ := strconv.Atoi(dateStr[4:6])

	// Validate month
	if month < 1 || month > 12 {
		return false
	}

	// Validate day (simple validation)
	if day < 1 || day > 31 {
		return false
	}

	// Gender digit determines century
	gender := int(genderByte - '0')
	switch gender {
	case 1, 2, 5, 6: // 1900s or foreigner 1900s
		year += 1900
	case 3, 4, 7, 8: // 2000s or foreigner 2000s
		year += 2000
	case 9, 0: // 1800s (rare)
		year += 1800
	}

	// Basic year validation
	if year < 1800 || year > 2100 {
		return false
	}

	return true
}

// validateRRNChecksum validates the checksum of RRN
func validateRRNChecksum(cleaned string) bool {
	sum := 0
	for i := 0; i < 12; i++ {
		digit := int(cleaned[i] - '0')
		sum += digit * rrnWeights[i]
	}

	checkDigit := int(cleaned[12] - '0')
	expected := (11 - (sum % 11)) % 10

	return checkDigit == expected
}

// IsKoreanRRN checks if the string matches Korean RRN pattern
func IsKoreanRRN(s string) bool {
	return rrnPattern.MatchString(s)
}

// IsForeignerRegistration checks if the RRN belongs to a foreigner
// Foreigners have gender digit 5-8
func IsForeignerRegistration(rrn string) bool {
	cleaned := ""
	for _, r := range rrn {
		if r >= '0' && r <= '9' {
			cleaned += string(r)
		}
	}

	if len(cleaned) != 13 {
		return false
	}

	genderDigit := int(cleaned[6] - '0')
	return genderDigit >= 5 && genderDigit <= 8
}

// ValidateDriverLicense validates Korean driver's license number
// Format: 지역코드(2)-년도(2)-일련번호(6)-체크(2)
// Example: 11-12-123456-78
func ValidateDriverLicense(license string) bool {
	// Remove hyphens
	cleaned := ""
	for _, r := range license {
		if r >= '0' && r <= '9' {
			cleaned += string(r)
		}
	}

	if len(cleaned) != 12 {
		return false
	}

	// Validate region code (first 2 digits)
	regionCode, _ := strconv.Atoi(cleaned[0:2])
	validRegions := map[int]bool{
		11: true, 12: true, 13: true, 14: true, 15: true, 16: true, 17: true, 18: true, 19: true, 20: true,
		21: true, 22: true, 23: true, 24: true, 25: true, 26: true, 28: true,
	}
	if !validRegions[regionCode] {
		return false
	}

	return true
}

// ValidatePassport validates Korean passport number
// Format: M + 8 digits (M00000000) for new format
// Or 2 letters + 7 digits for old format
func ValidatePassport(passport string) bool {
	if len(passport) < 8 || len(passport) > 9 {
		return false
	}

	// New format: starts with M, G, S, R followed by 8 digits
	newPassportPattern := regexp.MustCompile(`^[MGSR]\d{8}$`)
	if newPassportPattern.MatchString(passport) {
		return true
	}

	// Old format: 2 letters + 7 digits
	oldPassportPattern := regexp.MustCompile(`^[A-Z]{2}\d{7}$`)
	return oldPassportPattern.MatchString(passport)
}

// ValidateBusinessRegistration validates Korean business registration number
// Format: XXX-XX-XXXXX (10 digits)
func ValidateBusinessRegistration(bizNum string) bool {
	// Remove hyphens
	cleaned := ""
	for _, r := range bizNum {
		if r >= '0' && r <= '9' {
			cleaned += string(r)
		}
	}

	if len(cleaned) != 10 {
		return false
	}

	// Checksum validation
	weights := []int{1, 3, 7, 1, 3, 7, 1, 3, 5}
	sum := 0

	for i := 0; i < 9; i++ {
		digit := int(cleaned[i] - '0')
		sum += digit * weights[i]
	}

	// Special handling for the 9th position
	sum += (int(cleaned[8]-'0') * 5) / 10

	checkDigit := int(cleaned[9] - '0')
	expected := (10 - (sum % 10)) % 10

	return checkDigit == expected
}
