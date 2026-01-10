package models

// PIIType represents the type of personally identifiable information
type PIIType string

const (
	// Korean PII Types
	PIIKoreanRRN           PIIType = "KOREAN_RRN"            // 주민등록번호
	PIIKoreanForeignerReg  PIIType = "KOREAN_FOREIGNER_REG"  // 외국인등록번호
	PIIKoreanDriverLicense PIIType = "KOREAN_DRIVER_LICENSE" // 운전면허번호
	PIIKoreanPassport      PIIType = "KOREAN_PASSPORT"       // 여권번호
	PIIKoreanPhone         PIIType = "KOREAN_PHONE"          // 휴대폰번호
	PIIKoreanHealthInsur   PIIType = "KOREAN_HEALTH_INSUR"   // 건강보험번호

	// Financial PII Types
	PIICreditCard   PIIType = "CREDIT_CARD"   // 신용카드번호
	PIIBankAccount  PIIType = "BANK_ACCOUNT"  // 계좌번호
	PIIKoreanBizReg PIIType = "KOREAN_BIZ_REG" // 사업자등록번호

	// Global PII Types
	PIIUSSN  PIIType = "US_SSN"  // 미국 사회보장번호
	PIIEmail PIIType = "EMAIL"  // 이메일
	PIIIPv4  PIIType = "IPV4"   // IPv4 주소
	PIIIPv6  PIIType = "IPV6"   // IPv6 주소
	PIIIBAN  PIIType = "IBAN"   // 국제은행계좌번호
)

// Position represents the location of detected PII in text
type Position struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// DetectionResult represents a single PII detection result
type DetectionResult struct {
	Type       PIIType  `json:"type"`
	Value      string   `json:"value"`
	Masked     string   `json:"masked"`
	Position   Position `json:"position"`
	Confidence float64  `json:"confidence"`
	Context    string   `json:"context,omitempty"`
}

// ScanResult represents the complete scan result
type ScanResult struct {
	Found   bool              `json:"found"`
	Count   int               `json:"count"`
	Results []DetectionResult `json:"results"`
}
