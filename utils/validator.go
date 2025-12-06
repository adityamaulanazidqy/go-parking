package utils

import (
	"regexp"
)

func ValidateRegistrationNumber(regNum string) bool {
	// Bisa juga regex pak | Format: XX-XX-XX-XXXX
	pattern := `^[A-Z]{2}-\d{2}-[A-Z]{2}-\d{4}$`
	match, _ := regexp.MatchString(pattern, regNum)
	return match
}
