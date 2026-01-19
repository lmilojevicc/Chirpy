package auth

import "testing"

func TestHashing(t *testing.T) {
	testcases := []struct {
		name          string
		password      string
		inputToVerify string
		shouldMatch   bool
	}{
		{
			name:          "Valid Password Match",
			password:      "SuperSecret#",
			inputToVerify: "SuperSecret#",
			shouldMatch:   true,
		},
		{
			name:          "Wrong Password Mismatch",
			password:      "SuperSecret#",
			inputToVerify: "WrongPassword!",
			shouldMatch:   false,
		},
		{
			name:          "Empty Password",
			password:      "",
			inputToVerify: "",
			shouldMatch:   true,
		},
	}

	for _, tt := range testcases {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := HashPassword(tt.password)
			if err != nil {
				t.Fatalf("failed to hash password: %v", err)
			}
			if hash == tt.password {
				t.Error("hash should not be equal to plain password")
			}
			match, err := CheckPasswordHash(tt.inputToVerify, hash)
			if err != nil {
				t.Fatalf("failed to check hash: %v", err)
			}
			if match != tt.shouldMatch {
				t.Errorf("expected match %v, got %v", tt.shouldMatch, match)
			}
		})
	}
}

func TestHashRandomness(t *testing.T) {
	password := "SuperSecret#"
	hash1, _ := HashPassword(password)
	hash2, _ := HashPassword(password)

	if hash1 == hash2 {
		t.Errorf("hashes for the same password should be differentt due to unique salting")
	}
}
