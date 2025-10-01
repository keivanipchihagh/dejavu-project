package utils

import (
	"crypto/sha512"
	"fmt"
)

func HashPassword(password string) string {
	hashedPasswordBytes := sha512.Sum512([]byte(password))
	return fmt.Sprintf("%x", hashedPasswordBytes)
}
