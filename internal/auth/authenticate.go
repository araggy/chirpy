package auth

import (
	"github.com/alexedwards/argon2id"
)

func HashPassword(password string) (string, error) {
	hashed, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	return hashed, err
}

func CheckPasswordHash(password string, hash string) (bool, error) {
	isHashed, err := argon2id.ComparePasswordAndHash(password, hash)
	return isHashed, err
}
