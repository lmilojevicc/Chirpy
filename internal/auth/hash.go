package auth

import (
	"fmt"

	"github.com/alexedwards/argon2id"
)

func HashPassword(passsword string) (string, error) {
	hash, err := argon2id.CreateHash(passsword, argon2id.DefaultParams)
	if err != nil {
		return "", fmt.Errorf("couldn't hash password: %v", err)
	}

	return hash, nil
}

func CheckPasswordHash(password, hash string) (bool, error) {
	didMatch, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return false, fmt.Errorf("couldn't compare hashes: %v", err)
	}

	return didMatch, nil
}
