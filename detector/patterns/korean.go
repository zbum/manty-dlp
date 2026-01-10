package patterns

import (
	"regexp"
	"strings"

	"manty-dlp/detector/validators"
	"manty-dlp/models"
)

// Korean PII patterns
var (
	// 주민등록번호: YYMMDD-GNNNNNN
	KoreanRRNPattern = regexp.MustCompile(`\b(\d{2}(?:0[1-9]|1[0-2])(?:0[1-9]|[12]\d|3[01]))-?([1-8]\d{6})\b`)

	// 운전면허번호: XX-XX-XXXXXX-XX
	DriverLicensePattern = regexp.MustCompile(`\b(\d{2})-?(\d{2})-?(\d{6})-?(\d{2})\b`)

	// 여권번호: M/G/S/R + 8자리 또는 영문2자리 + 7자리
	PassportPattern = regexp.MustCompile(`\b([MGSR]\d{8}|[A-Z]{2}\d{7})\b`)

	// 휴대폰번호: 010-XXXX-XXXX, 011/016/017/018/019-XXX-XXXX
	PhonePattern = regexp.MustCompile(`\b(01[016789])-?(\d{3,4})-?(\d{4})\b`)

	// 건강보험번호: 14자리
	HealthInsurancePattern = regexp.MustCompile(`\b(\d{14})\b`)

	// 신용카드번호: 16자리 (XXXX-XXXX-XXXX-XXXX)
	CreditCardPattern = regexp.MustCompile(`\b(\d{4})[\s-]?(\d{4})[\s-]?(\d{4})[\s-]?(\d{4})\b`)

	// 계좌번호 패턴 (은행별로 다름, 10-14자리)
	BankAccountPattern = regexp.MustCompile(`\b(\d{3,4})[-\s]?(\d{2,6})[-\s]?(\d{2,6})[-\s]?(\d{0,2})\b`)

	// 사업자등록번호: XXX-XX-XXXXX
	BusinessRegPattern = regexp.MustCompile(`\b(\d{3})-?(\d{2})-?(\d{5})\b`)
)

// KoreanPatternMatcher detects Korean PII
type KoreanPatternMatcher struct{}

// NewKoreanPatternMatcher creates a new Korean pattern matcher
func NewKoreanPatternMatcher() *KoreanPatternMatcher {
	return &KoreanPatternMatcher{}
}

// DetectAll detects all Korean PII in the given text
func (m *KoreanPatternMatcher) DetectAll(text string) []models.DetectionResult {
	var results []models.DetectionResult

	results = append(results, m.detectRRN(text)...)
	results = append(results, m.detectDriverLicense(text)...)
	results = append(results, m.detectPassport(text)...)
	results = append(results, m.detectPhone(text)...)
	results = append(results, m.detectCreditCard(text)...)
	results = append(results, m.detectBankAccount(text)...)
	results = append(results, m.detectBusinessReg(text)...)

	return results
}

// detectRRN detects Korean Resident Registration Numbers
func (m *KoreanPatternMatcher) detectRRN(text string) []models.DetectionResult {
	var results []models.DetectionResult

	matches := KoreanRRNPattern.FindAllStringSubmatchIndex(text, -1)
	for _, match := range matches {
		if len(match) >= 2 {
			value := text[match[0]:match[1]]
			// Validate using checksum
			if validators.ValidateKoreanRRN(value) {
				piiType := models.PIIKoreanRRN
				if validators.IsForeignerRegistration(value) {
					piiType = models.PIIKoreanForeignerReg
				}

				results = append(results, models.DetectionResult{
					Type:       piiType,
					Value:      value,
					Masked:     maskRRN(value),
					Position:   models.Position{Start: match[0], End: match[1]},
					Confidence: 0.95,
				})
			}
		}
	}

	return results
}

// detectDriverLicense detects Korean driver's license numbers
func (m *KoreanPatternMatcher) detectDriverLicense(text string) []models.DetectionResult {
	var results []models.DetectionResult

	matches := DriverLicensePattern.FindAllStringSubmatchIndex(text, -1)
	for _, match := range matches {
		if len(match) >= 2 {
			value := text[match[0]:match[1]]
			if validators.ValidateDriverLicense(value) {
				results = append(results, models.DetectionResult{
					Type:       models.PIIKoreanDriverLicense,
					Value:      value,
					Masked:     maskDriverLicense(value),
					Position:   models.Position{Start: match[0], End: match[1]},
					Confidence: 0.90,
				})
			}
		}
	}

	return results
}

// detectPassport detects Korean passport numbers
func (m *KoreanPatternMatcher) detectPassport(text string) []models.DetectionResult {
	var results []models.DetectionResult

	matches := PassportPattern.FindAllStringIndex(text, -1)
	for _, match := range matches {
		value := text[match[0]:match[1]]
		if validators.ValidatePassport(value) {
			results = append(results, models.DetectionResult{
				Type:       models.PIIKoreanPassport,
				Value:      value,
				Masked:     maskPassport(value),
				Position:   models.Position{Start: match[0], End: match[1]},
				Confidence: 0.85,
			})
		}
	}

	return results
}

// detectPhone detects Korean phone numbers
func (m *KoreanPatternMatcher) detectPhone(text string) []models.DetectionResult {
	var results []models.DetectionResult

	matches := PhonePattern.FindAllStringIndex(text, -1)
	for _, match := range matches {
		value := text[match[0]:match[1]]
		results = append(results, models.DetectionResult{
			Type:       models.PIIKoreanPhone,
			Value:      value,
			Masked:     maskPhone(value),
			Position:   models.Position{Start: match[0], End: match[1]},
			Confidence: 0.85,
		})
	}

	return results
}

// detectCreditCard detects credit card numbers
func (m *KoreanPatternMatcher) detectCreditCard(text string) []models.DetectionResult {
	var results []models.DetectionResult

	matches := CreditCardPattern.FindAllStringIndex(text, -1)
	for _, match := range matches {
		value := text[match[0]:match[1]]
		if validators.ValidateLuhn(value) {
			results = append(results, models.DetectionResult{
				Type:       models.PIICreditCard,
				Value:      value,
				Masked:     maskCreditCard(value),
				Position:   models.Position{Start: match[0], End: match[1]},
				Confidence: 0.95,
			})
		}
	}

	return results
}

// detectBankAccount detects bank account numbers
func (m *KoreanPatternMatcher) detectBankAccount(text string) []models.DetectionResult {
	var results []models.DetectionResult

	matches := BankAccountPattern.FindAllStringIndex(text, -1)
	for _, match := range matches {
		value := text[match[0]:match[1]]
		// Basic length check for bank accounts (10-14 digits)
		cleaned := ""
		for _, r := range value {
			if r >= '0' && r <= '9' {
				cleaned += string(r)
			}
		}
		if len(cleaned) >= 10 && len(cleaned) <= 14 {
			results = append(results, models.DetectionResult{
				Type:       models.PIIBankAccount,
				Value:      value,
				Masked:     maskBankAccount(value),
				Position:   models.Position{Start: match[0], End: match[1]},
				Confidence: 0.70,
			})
		}
	}

	return results
}

// detectBusinessReg detects business registration numbers
func (m *KoreanPatternMatcher) detectBusinessReg(text string) []models.DetectionResult {
	var results []models.DetectionResult

	matches := BusinessRegPattern.FindAllStringIndex(text, -1)
	for _, match := range matches {
		value := text[match[0]:match[1]]
		if validators.ValidateBusinessRegistration(value) {
			results = append(results, models.DetectionResult{
				Type:       models.PIIKoreanBizReg,
				Value:      value,
				Masked:     maskBusinessReg(value),
				Position:   models.Position{Start: match[0], End: match[1]},
				Confidence: 0.90,
			})
		}
	}

	return results
}

// Masking functions
func maskRRN(rrn string) string {
	if len(rrn) >= 14 {
		return rrn[:7] + "*******"
	}
	if len(rrn) >= 13 {
		return rrn[:6] + "-*******"
	}
	return strings.Repeat("*", len(rrn))
}

func maskDriverLicense(license string) string {
	// Mask the last 8 digits
	if len(license) >= 14 {
		return license[:6] + "********"
	}
	return strings.Repeat("*", len(license))
}

func maskPassport(passport string) string {
	if len(passport) >= 2 {
		return passport[:2] + strings.Repeat("*", len(passport)-2)
	}
	return strings.Repeat("*", len(passport))
}

func maskPhone(phone string) string {
	// Mask middle and last parts
	cleaned := ""
	for _, r := range phone {
		if r >= '0' && r <= '9' {
			cleaned += string(r)
		}
	}
	if len(cleaned) >= 10 {
		return cleaned[:3] + "-****-****"
	}
	return strings.Repeat("*", len(phone))
}

func maskCreditCard(card string) string {
	// Show first 4 and last 4 digits
	cleaned := ""
	for _, r := range card {
		if r >= '0' && r <= '9' {
			cleaned += string(r)
		}
	}
	if len(cleaned) >= 16 {
		return cleaned[:4] + "-****-****-" + cleaned[12:]
	}
	return strings.Repeat("*", len(card))
}

func maskBankAccount(account string) string {
	cleaned := ""
	for _, r := range account {
		if r >= '0' && r <= '9' {
			cleaned += string(r)
		}
	}
	if len(cleaned) >= 4 {
		return cleaned[:4] + strings.Repeat("*", len(cleaned)-4)
	}
	return strings.Repeat("*", len(account))
}

func maskBusinessReg(bizReg string) string {
	cleaned := ""
	for _, r := range bizReg {
		if r >= '0' && r <= '9' {
			cleaned += string(r)
		}
	}
	if len(cleaned) >= 10 {
		return cleaned[:3] + "-**-*****"
	}
	return strings.Repeat("*", len(bizReg))
}
