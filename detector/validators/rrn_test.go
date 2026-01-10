package validators

import "testing"

func TestValidateKoreanRRN(t *testing.T) {
	tests := []struct {
		name     string
		rrn      string
		expected bool
	}{
		// Note: These are test patterns, not real RRNs
		{"Valid format with hyphen", "900101-1234567", false}, // Invalid checksum
		{"Valid format without hyphen", "9001011234567", false}, // Invalid checksum
		{"Invalid month", "901301-1234567", false},
		{"Invalid day", "900132-1234567", false},
		{"Invalid gender digit", "900101-0234567", false},
		{"Too short", "900101-123456", false},
		{"Too long", "900101-12345678", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateKoreanRRN(tt.rrn)
			if result != tt.expected {
				t.Errorf("ValidateKoreanRRN(%s) = %v, expected %v", tt.rrn, result, tt.expected)
			}
		})
	}
}

func TestValidateDriverLicense(t *testing.T) {
	tests := []struct {
		name     string
		license  string
		expected bool
	}{
		{"Valid Seoul", "11-12-123456-78", true},
		{"Valid Busan", "12-12-123456-78", true},
		{"Invalid region", "99-12-123456-78", false},
		{"Too short", "11-12-12345-78", false},
		{"Without hyphens", "111212345678", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateDriverLicense(tt.license)
			if result != tt.expected {
				t.Errorf("ValidateDriverLicense(%s) = %v, expected %v", tt.license, result, tt.expected)
			}
		})
	}
}

func TestValidatePassport(t *testing.T) {
	tests := []struct {
		name     string
		passport string
		expected bool
	}{
		{"Valid new format M", "M12345678", true},
		{"Valid new format G", "G12345678", true},
		{"Valid new format S", "S12345678", true},
		{"Valid new format R", "R12345678", true},
		{"Valid old format", "AB1234567", true},
		{"Invalid format", "X12345", false},
		{"Too short", "M1234567", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidatePassport(tt.passport)
			if result != tt.expected {
				t.Errorf("ValidatePassport(%s) = %v, expected %v", tt.passport, result, tt.expected)
			}
		})
	}
}

func TestIsForeignerRegistration(t *testing.T) {
	tests := []struct {
		name     string
		rrn      string
		expected bool
	}{
		{"Korean male 1900s", "900101-1234567", false},
		{"Korean female 1900s", "900101-2234567", false},
		{"Korean male 2000s", "100101-3234567", false},
		{"Korean female 2000s", "100101-4234567", false},
		{"Foreigner male 1900s", "900101-5234567", true},
		{"Foreigner female 1900s", "900101-6234567", true},
		{"Foreigner male 2000s", "100101-7234567", true},
		{"Foreigner female 2000s", "100101-8234567", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsForeignerRegistration(tt.rrn)
			if result != tt.expected {
				t.Errorf("IsForeignerRegistration(%s) = %v, expected %v", tt.rrn, result, tt.expected)
			}
		})
	}
}
