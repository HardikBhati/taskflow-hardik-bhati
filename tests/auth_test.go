package tests

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestRegister_Success(t *testing.T) {
	email := fmt.Sprintf("test-%d@example.com", time.Now().UnixNano())
	resp := doRequest("POST", "/auth/register", map[string]string{
		"name":     "Integration User",
		"email":    email,
		"password": "securepassword",
	}, "")

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}

	body := parseJSON(resp)
	if body["token"] == nil || body["token"] == "" {
		t.Fatal("expected token in response")
	}
	user, ok := body["user"].(map[string]any)
	if !ok {
		t.Fatal("expected user object in response")
	}
	if user["email"] != email {
		t.Fatalf("expected email %s, got %s", email, user["email"])
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	email := fmt.Sprintf("dup-%d@example.com", time.Now().UnixNano())
	doRequest("POST", "/auth/register", map[string]string{
		"name":     "User One",
		"email":    email,
		"password": "securepassword",
	}, "")

	resp := doRequest("POST", "/auth/register", map[string]string{
		"name":     "User Two",
		"email":    email,
		"password": "securepassword",
	}, "")

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}

	body := parseJSON(resp)
	fields, _ := body["fields"].(map[string]any)
	if fields["email"] == nil {
		t.Fatal("expected email validation error")
	}
}

func TestRegister_ValidationError(t *testing.T) {
	resp := doRequest("POST", "/auth/register", map[string]string{
		"name":     "",
		"email":    "",
		"password": "",
	}, "")

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}

	body := parseJSON(resp)
	if body["error"] != "validation failed" {
		t.Fatal("expected 'validation failed' error")
	}
}

func TestLogin_Success(t *testing.T) {
	email := fmt.Sprintf("login-%d@example.com", time.Now().UnixNano())
	doRequest("POST", "/auth/register", map[string]string{
		"name":     "Login User",
		"email":    email,
		"password": "securepassword",
	}, "")

	resp := doRequest("POST", "/auth/login", map[string]string{
		"email":    email,
		"password": "securepassword",
	}, "")

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	body := parseJSON(resp)
	if body["token"] == nil || body["token"] == "" {
		t.Fatal("expected token in response")
	}

	// Save token for other tests
	testToken = body["token"].(string)
}

func TestLogin_WrongPassword(t *testing.T) {
	email := fmt.Sprintf("wrong-%d@example.com", time.Now().UnixNano())
	doRequest("POST", "/auth/register", map[string]string{
		"name":     "Wrong Pass User",
		"email":    email,
		"password": "securepassword",
	}, "")

	resp := doRequest("POST", "/auth/login", map[string]string{
		"email":    email,
		"password": "wrongpassword",
	}, "")

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestProtectedRoute_NoToken(t *testing.T) {
	resp := doRequest("GET", "/projects", nil, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}
