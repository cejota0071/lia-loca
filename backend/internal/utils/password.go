package utils

import (
	"golang.org/x/crypto/bcrypt"
)

const Cost = 12

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), Cost)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

func IsHashedPassword(password string) bool {
	return len(password) > 60
}
