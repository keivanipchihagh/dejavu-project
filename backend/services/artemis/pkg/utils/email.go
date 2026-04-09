package utils

import "regexp"

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

// IsValidEmail checks if an email is valid
func IsValidEmail(email string) bool {
	return emailRegex.MatchString(email)
}

// IsStrongPassword checks if a password is strong
func IsStrongPassword(password string) bool {
	return len(password) >= 8 &&
		regexp.MustCompile(`[A-Z]`).MatchString(password) && // At least one uppercase letter
		regexp.MustCompile(`[a-z]`).MatchString(password) && // At least one lowercase letter
		regexp.MustCompile(`[0-9]`).MatchString(password) && // At least one number
		regexp.MustCompile(`[!@#$%^&*]`).MatchString(password) // At least one special character
}
