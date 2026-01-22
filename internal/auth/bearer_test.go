package auth

import (
	"net/http"
	"testing"
)

func TestGetBearerToken(t *testing.T) {
	tests := []struct {
		name          string
		headers       http.Header
		expectedToken string
		expectError   bool
	}{
		{
			name: "Valid Bearer Token",
			headers: http.Header{
				"Authorization": []string{"Bearer my-token-123"},
			},
			expectedToken: "my-token-123",
			expectError:   false,
		},
		{
			name: "Missing Authorization Header",
			headers: http.Header{
				"Content-Type": []string{"application/json"},
			},
			expectedToken: "",
			expectError:   true,
		},
		{
			name: "Malformed Header (Missing Token)",
			headers: http.Header{
				"Authorization": []string{"Bearer"},
			},
			expectedToken: "",
			expectError:   true,
		},
		{
			name: "Wrong Scheme (Basic)",
			headers: http.Header{
				"Authorization": []string{"Basic some-creds"},
			},
			expectedToken: "",
			expectError:   true,
		},
		{
			name: "Extra Whitespace",
			headers: http.Header{
				"Authorization": []string{"  Bearer   token-with-spaces   "},
			},
			expectedToken: "token-with-spaces",
			expectError:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := GetBearerToken(tt.headers)

			if (err != nil) != tt.expectError {
				t.Errorf("GetBearerToken() error = %v, expectedError %v", err, tt.expectError)
			}

			if token != tt.expectedToken {
				t.Errorf("expected token %v, got %v", tt.expectedToken, token)
			}
		})
	}
}
