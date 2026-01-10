package patterns

import (
	"regexp"
	"strings"

	"manty-dlp/detector/validators"
	"manty-dlp/models"
)

// Global PII patterns
var (
	// US Social Security Number: XXX-XX-XXXX
	USSNPattern = regexp.MustCompile(`\b(\d{3})-?(\d{2})-?(\d{4})\b`)

	// Email address
	EmailPattern = regexp.MustCompile(`\b[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}\b`)

	// IPv4 address
	IPv4Pattern = regexp.MustCompile(`\b(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\b`)

	// IPv6 address (simplified)
	IPv6Pattern = regexp.MustCompile(`\b(?:[0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}\b|` +
		`\b(?:[0-9a-fA-F]{1,4}:){1,7}:\b|` +
		`\b(?:[0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}\b|` +
		`\b::(?:[0-9a-fA-F]{1,4}:){0,5}[0-9a-fA-F]{1,4}\b`)

	// IBAN: 2 letter country code + 2 check digits + up to 30 alphanumeric
	IBANPattern = regexp.MustCompile(`\b[A-Z]{2}\d{2}[A-Z0-9]{4,30}\b`)

	// International credit card patterns
	VisaPattern       = regexp.MustCompile(`\b4\d{3}[\s-]?\d{4}[\s-]?\d{4}[\s-]?\d{4}\b`)
	MastercardPattern = regexp.MustCompile(`\b5[1-5]\d{2}[\s-]?\d{4}[\s-]?\d{4}[\s-]?\d{4}\b`)
	AmexPattern       = regexp.MustCompile(`\b3[47]\d{2}[\s-]?\d{6}[\s-]?\d{5}\b`)
	DiscoverPattern   = regexp.MustCompile(`\b6011[\s-]?\d{4}[\s-]?\d{4}[\s-]?\d{4}\b`)
)

// GlobalPatternMatcher detects global PII
type GlobalPatternMatcher struct{}

// NewGlobalPatternMatcher creates a new global pattern matcher
func NewGlobalPatternMatcher() *GlobalPatternMatcher {
	return &GlobalPatternMatcher{}
}

// DetectAll detects all global PII in the given text
func (m *GlobalPatternMatcher) DetectAll(text string) []models.DetectionResult {
	var results []models.DetectionResult

	results = append(results, m.detectSSN(text)...)
	results = append(results, m.detectEmail(text)...)
	results = append(results, m.detectIPv4(text)...)
	results = append(results, m.detectIPv6(text)...)
	results = append(results, m.detectIBAN(text)...)
	results = append(results, m.detectInternationalCards(text)...)

	return results
}

// detectSSN detects US Social Security Numbers
func (m *GlobalPatternMatcher) detectSSN(text string) []models.DetectionResult {
	var results []models.DetectionResult

	matches := USSNPattern.FindAllStringIndex(text, -1)
	for _, match := range matches {
		value := text[match[0]:match[1]]
		if validators.ValidateUSSSN(value) {
			results = append(results, models.DetectionResult{
				Type:       models.PIIUSSN,
				Value:      value,
				Masked:     maskSSN(value),
				Position:   models.Position{Start: match[0], End: match[1]},
				Confidence: 0.90,
			})
		}
	}

	return results
}

// detectEmail detects email addresses
func (m *GlobalPatternMatcher) detectEmail(text string) []models.DetectionResult {
	var results []models.DetectionResult

	matches := EmailPattern.FindAllStringIndex(text, -1)
	for _, match := range matches {
		value := text[match[0]:match[1]]
		results = append(results, models.DetectionResult{
			Type:       models.PIIEmail,
			Value:      value,
			Masked:     maskEmail(value),
			Position:   models.Position{Start: match[0], End: match[1]},
			Confidence: 0.95,
		})
	}

	return results
}

// detectIPv4 detects IPv4 addresses
func (m *GlobalPatternMatcher) detectIPv4(text string) []models.DetectionResult {
	var results []models.DetectionResult

	matches := IPv4Pattern.FindAllStringIndex(text, -1)
	for _, match := range matches {
		value := text[match[0]:match[1]]
		// Skip common non-PII IPs like localhost
		if value == "127.0.0.1" || value == "0.0.0.0" {
			continue
		}
		results = append(results, models.DetectionResult{
			Type:       models.PIIIPv4,
			Value:      value,
			Masked:     maskIPv4(value),
			Position:   models.Position{Start: match[0], End: match[1]},
			Confidence: 0.70,
		})
	}

	return results
}

// detectIPv6 detects IPv6 addresses
func (m *GlobalPatternMatcher) detectIPv6(text string) []models.DetectionResult {
	var results []models.DetectionResult

	matches := IPv6Pattern.FindAllStringIndex(text, -1)
	for _, match := range matches {
		value := text[match[0]:match[1]]
		// Skip loopback
		if value == "::1" {
			continue
		}
		results = append(results, models.DetectionResult{
			Type:       models.PIIIPv6,
			Value:      value,
			Masked:     maskIPv6(value),
			Position:   models.Position{Start: match[0], End: match[1]},
			Confidence: 0.70,
		})
	}

	return results
}

// detectIBAN detects International Bank Account Numbers
func (m *GlobalPatternMatcher) detectIBAN(text string) []models.DetectionResult {
	var results []models.DetectionResult

	matches := IBANPattern.FindAllStringIndex(text, -1)
	for _, match := range matches {
		value := text[match[0]:match[1]]
		if validators.ValidateIBAN(value) {
			results = append(results, models.DetectionResult{
				Type:       models.PIIIBAN,
				Value:      value,
				Masked:     maskIBAN(value),
				Position:   models.Position{Start: match[0], End: match[1]},
				Confidence: 0.95,
			})
		}
	}

	return results
}

// detectInternationalCards detects international credit card numbers
func (m *GlobalPatternMatcher) detectInternationalCards(text string) []models.DetectionResult {
	var results []models.DetectionResult

	patterns := []*regexp.Regexp{
		VisaPattern,
		MastercardPattern,
		AmexPattern,
		DiscoverPattern,
	}

	seen := make(map[string]bool)

	for _, pattern := range patterns {
		matches := pattern.FindAllStringIndex(text, -1)
		for _, match := range matches {
			value := text[match[0]:match[1]]
			if seen[value] {
				continue
			}
			if validators.ValidateLuhn(value) {
				seen[value] = true
				results = append(results, models.DetectionResult{
					Type:       models.PIICreditCard,
					Value:      value,
					Masked:     maskCreditCard(value),
					Position:   models.Position{Start: match[0], End: match[1]},
					Confidence: 0.95,
				})
			}
		}
	}

	return results
}

// Masking functions for global PII
func maskSSN(ssn string) string {
	cleaned := ""
	for _, r := range ssn {
		if r >= '0' && r <= '9' {
			cleaned += string(r)
		}
	}
	if len(cleaned) >= 9 {
		return "***-**-" + cleaned[5:]
	}
	return strings.Repeat("*", len(ssn))
}

func maskEmail(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return strings.Repeat("*", len(email))
	}

	username := parts[0]
	domain := parts[1]

	maskedUser := ""
	if len(username) > 2 {
		maskedUser = string(username[0]) + strings.Repeat("*", len(username)-2) + string(username[len(username)-1])
	} else {
		maskedUser = strings.Repeat("*", len(username))
	}

	return maskedUser + "@" + domain
}

func maskIPv4(ip string) string {
	parts := strings.Split(ip, ".")
	if len(parts) != 4 {
		return strings.Repeat("*", len(ip))
	}
	return parts[0] + ".***.***." + parts[3]
}

func maskIPv6(ip string) string {
	if len(ip) > 8 {
		return ip[:4] + strings.Repeat("*", len(ip)-8) + ip[len(ip)-4:]
	}
	return strings.Repeat("*", len(ip))
}

func maskIBAN(iban string) string {
	if len(iban) >= 8 {
		return iban[:4] + strings.Repeat("*", len(iban)-8) + iban[len(iban)-4:]
	}
	return strings.Repeat("*", len(iban))
}
