package validators

// ValidateLuhn validates a number using the Luhn algorithm
// Used for credit card validation
func ValidateLuhn(number string) bool {
	var sum int
	var alternate bool

	// Remove any spaces or dashes
	cleaned := ""
	for _, r := range number {
		if r >= '0' && r <= '9' {
			cleaned += string(r)
		}
	}

	if len(cleaned) < 13 || len(cleaned) > 19 {
		return false
	}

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

// GetCardType returns the credit card type based on the number
func GetCardType(number string) string {
	// Remove spaces and dashes
	cleaned := ""
	for _, r := range number {
		if r >= '0' && r <= '9' {
			cleaned += string(r)
		}
	}

	if len(cleaned) < 13 {
		return "UNKNOWN"
	}

	// Check card type based on prefix
	switch {
	case len(cleaned) == 15 && (cleaned[:2] == "34" || cleaned[:2] == "37"):
		return "AMEX"
	case len(cleaned) == 16 && cleaned[0] == '4':
		return "VISA"
	case len(cleaned) == 16 && cleaned[:2] >= "51" && cleaned[:2] <= "55":
		return "MASTERCARD"
	case len(cleaned) == 16 && cleaned[:4] == "6011":
		return "DISCOVER"
	case len(cleaned) >= 12 && len(cleaned) <= 19 && cleaned[:2] == "36":
		return "DINERS"
	case len(cleaned) == 16 && cleaned[:4] >= "3528" && cleaned[:4] <= "3589":
		return "JCB"
	case len(cleaned) == 16 && (cleaned[:4] == "9410" || cleaned[:4] == "9411"):
		return "BC" // BC카드
	case len(cleaned) == 16:
		return "GENERIC"
	default:
		return "UNKNOWN"
	}
}
