package auth

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestPasswordRoundTrip(t *testing.T) {
	// 1. hash a password with HashPassword, fail the test if err != nil
	// 2. call CheckPasswordHash with the same password and that hash
	// 3. fail the test if match is not what you expect

	password := "mysecretpassword"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	match, err := CheckPasswordHash(password, hash)
	if err != nil {
		t.Fatalf("failed to check password hash: %v", err)
	}
	if !match {
		t.Errorf("expected password to match hash")
	}
}

func TestJWTRoundTrip(t *testing.T) {
	// 1. create a JWT with MakeJWT, fail the test if err != nil
	// 2. call ValidateJWT with that token and the same secret
	// 3. fail the test if the returned userID is not what you expect

	userID := "123e4567-e89b-12d3-a456-426614174000"
	tokenSecret := "mysecretkey"
	expiresIn := 1 * time.Hour

	token, err := MakeJWT(uuid.MustParse(userID), tokenSecret, expiresIn)
	if err != nil {
		t.Fatalf("failed to make JWT: %v", err)
	}

	returnedUserID, err := ValidateJWT(token, tokenSecret)
	if err != nil {
		t.Fatalf("failed to validate JWT: %v", err)
	}
	if returnedUserID.String() != userID {
		t.Errorf("expected userID %s, got %s", userID, returnedUserID.String())
	}
}

func TestJWTExpiration(t *testing.T) {
	// 1. create a JWT with MakeJWT that expires in 1 second
	// 2. sleep for 2 seconds
	// 3. call ValidateJWT with that token and the same secret
	// 4. fail the test if err is nil

	userID := "123e4567-e89b-12d3-a456-426614174000"
	tokenSecret := "mysecretkey"
	expiresIn := 1 * time.Second

	token, err := MakeJWT(uuid.MustParse(userID), tokenSecret, expiresIn)
	if err != nil {
		t.Fatalf("failed to make JWT: %v", err)
	}

	time.Sleep(2 * time.Second)

	_, err = ValidateJWT(token, tokenSecret)
	if err == nil {
		t.Errorf("expected error validating expired JWT, got nil")
	}
}

func TestJWTInvalidSecret(t *testing.T) {
	// 1. create a JWT with MakeJWT
	// 2. call ValidateJWT with that token and a different secret
	// 3. fail the test if err is nil

	userID := "123e4567-e89b-12d3-a456-426614174000"
	tokenSecret := "mysecretkey"
	invalidSecret := "invalidsecret"
	expiresIn := 1 * time.Hour

	token, err := MakeJWT(uuid.MustParse(userID), tokenSecret, expiresIn)
	if err != nil {
		t.Fatalf("failed to make JWT: %v", err)
	}

	_, err = ValidateJWT(token, invalidSecret)
	if err == nil {
		t.Errorf("expected error validating JWT with invalid secret, got nil")
	}
}

func TestGetBearerToken(t *testing.T) {
	// 1. create a http.Header with a valid Authorization header
	// 2. call GetBearerToken with that header
	// 3. fail the test if the returned token is not what you expect

	header := make(http.Header)
	expectedToken := "mytoken"
	header.Set("Authorization", "Bearer "+expectedToken)

	token, err := GetBearerToken(header)
	if err != nil {
		t.Fatalf("failed to get bearer token: %v", err)
	}
	if token != expectedToken {
		t.Errorf("expected token %s, got %s", expectedToken, token)
	}
}

func TestGetBearerTokenMissingHeader(t *testing.T) {
	// 1. create a http.Header without an Authorization header
	// 2. call GetBearerToken with that header
	// 3. fail the test if err is nil

	header := make(http.Header)

	_, err := GetBearerToken(header)
	if err == nil {
		t.Errorf("expected error getting bearer token with missing header, got nil")
	}
}

func TestGetBearerTokenInvalidFormat(t *testing.T) {
	// 1. create a http.Header with an invalid Authorization header
	// 2. call GetBearerToken with that header
	// 3. fail the test if err is nil

	header := make(http.Header)
	header.Set("Authorization", "InvalidFormat mytoken")

	_, err := GetBearerToken(header)
	if err == nil {
		t.Errorf("expected error getting bearer token with invalid format, got nil")
	}
}

func TestGetBearerTokenEmptyToken(t *testing.T) {
	// 1. create a http.Header with an empty token in the Authorization header
	// 2. call GetBearerToken with that header
	// 3. fail the test if err is nil

	header := make(http.Header)
	header.Set("Authorization", "Bearer ")

	_, err := GetBearerToken(header)
	if err == nil {
		t.Errorf("expected error getting bearer token with empty token, got nil")
	}
}

func TestGetBearerTokenWhitespaceToken(t *testing.T) {
	// 1. create a http.Header with a whitespace token in the Authorization header
	// 2. call GetBearerToken with that header
	// 3. fail the test if err is nil

	header := make(http.Header)
	header.Set("Authorization", "Bearer    ")

	_, err := GetBearerToken(header)
	if err == nil {
		t.Errorf("expected error getting bearer token with whitespace token, got nil")
	}
}

func TestGetBearerTokenExtraSpaces(t *testing.T) {
	// 1. create a http.Header with extra spaces in the Authorization header
	// 2. call GetBearerToken with that header
	// 3. fail the test if the returned token is not what you expect

	header := make(http.Header)
	expectedToken := "mytoken"
	header.Set("Authorization", "Bearer    "+expectedToken+"   ")

	token, err := GetBearerToken(header)
	if err != nil {
		t.Fatalf("failed to get bearer token: %v", err)
	}
	if token != expectedToken {
		t.Errorf("expected token %s, got %s", expectedToken, token)
	}
}
