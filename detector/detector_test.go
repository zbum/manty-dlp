package detector

import (
	"testing"

	"manty-dlp/config"
	"manty-dlp/models"
)

func TestDetectorScan(t *testing.T) {
	cfg := &config.DetectorConfig{
		EnableKoreanPII: true,
		EnableGlobalPII: true,
		MinConfidence:   0.5,
	}
	det := NewDetector(cfg)

	tests := []struct {
		name          string
		text          string
		expectedTypes []models.PIIType
		minCount      int
	}{
		{
			name:          "Korean phone number",
			text:          "연락처: 010-1234-5678",
			expectedTypes: []models.PIIType{models.PIIKoreanPhone},
			minCount:      1,
		},
		{
			name:          "Email address",
			text:          "이메일: test@example.com",
			expectedTypes: []models.PIIType{models.PIIEmail},
			minCount:      1,
		},
		{
			name:          "Credit card number",
			text:          "카드번호: 4111-1111-1111-1111",
			expectedTypes: []models.PIIType{models.PIICreditCard},
			minCount:      1,
		},
		{
			name:          "Multiple PII",
			text:          "연락처: 010-1234-5678, 이메일: user@test.com",
			expectedTypes: []models.PIIType{models.PIIKoreanPhone, models.PIIEmail},
			minCount:      2,
		},
		{
			name:          "No PII",
			text:          "This is a normal text without any PII.",
			expectedTypes: []models.PIIType{},
			minCount:      0,
		},
		{
			name:          "IPv4 address",
			text:          "서버 주소: 192.168.1.100",
			expectedTypes: []models.PIIType{models.PIIIPv4},
			minCount:      1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := det.Scan(tt.text)

			if result.Count < tt.minCount {
				t.Errorf("Expected at least %d results, got %d", tt.minCount, result.Count)
			}

			if tt.minCount > 0 && !result.Found {
				t.Error("Expected Found to be true")
			}

			if tt.minCount == 0 && result.Found {
				t.Error("Expected Found to be false")
			}

			// Check if expected types are found
			for _, expectedType := range tt.expectedTypes {
				found := false
				for _, r := range result.Results {
					if r.Type == expectedType {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Expected to find type %s", expectedType)
				}
			}
		})
	}
}

func TestDetectorScanWithOptions(t *testing.T) {
	cfg := &config.DetectorConfig{
		EnableKoreanPII: true,
		EnableGlobalPII: true,
		MinConfidence:   0.5,
	}
	det := NewDetector(cfg)

	text := "연락처: 010-1234-5678, 이메일: user@test.com"

	t.Run("Filter by enabled types", func(t *testing.T) {
		options := &models.ScanOptions{
			EnabledTypes: []models.PIIType{models.PIIKoreanPhone},
		}
		result := det.ScanWithOptions(text, options)

		for _, r := range result.Results {
			if r.Type != models.PIIKoreanPhone {
				t.Errorf("Expected only KOREAN_PHONE, got %s", r.Type)
			}
		}
	})

	t.Run("Filter by disabled types", func(t *testing.T) {
		options := &models.ScanOptions{
			DisabledTypes: []models.PIIType{models.PIIKoreanPhone},
		}
		result := det.ScanWithOptions(text, options)

		for _, r := range result.Results {
			if r.Type == models.PIIKoreanPhone {
				t.Error("KOREAN_PHONE should be filtered out")
			}
		}
	})

	t.Run("Include context", func(t *testing.T) {
		options := &models.ScanOptions{
			IncludeContext: true,
			ContextLength:  20,
		}
		result := det.ScanWithOptions(text, options)

		for _, r := range result.Results {
			if r.Context == "" {
				t.Error("Expected context to be included")
			}
		}
	})
}

func TestMasking(t *testing.T) {
	cfg := &config.DetectorConfig{
		EnableKoreanPII: true,
		EnableGlobalPII: true,
		MinConfidence:   0.5,
	}
	det := NewDetector(cfg)

	tests := []struct {
		name        string
		text        string
		checkMasked func(string) bool
	}{
		{
			name: "Phone masking",
			text: "010-1234-5678",
			checkMasked: func(masked string) bool {
				return masked == "010-****-****"
			},
		},
		{
			name: "Email masking",
			text: "test@example.com",
			checkMasked: func(masked string) bool {
				return masked == "t**t@example.com"
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := det.Scan(tt.text)
			if result.Count > 0 {
				if !tt.checkMasked(result.Results[0].Masked) {
					t.Errorf("Unexpected masked value: %s", result.Results[0].Masked)
				}
			}
		})
	}
}
