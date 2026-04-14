package tests

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

func getAuthToken(t *testing.T) string {
	t.Helper()
	email := fmt.Sprintf("proj-%d@example.com", time.Now().UnixNano())
	resp := doRequest("POST", "/auth/register", map[string]string{
		"name":     "Project User",
		"email":    email,
		"password": "securepassword",
	}, "")
	body := parseJSON(resp)
	token, ok := body["token"].(string)
	if !ok || token == "" {
		t.Fatal("failed to get auth token")
	}
	return token
}

func TestCreateProject_Success(t *testing.T) {
	token := getAuthToken(t)

	resp := doRequest("POST", "/projects", map[string]string{
		"name":        "Test Project",
		"description": "A test project",
	}, token)

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}

	body := parseJSON(resp)
	if body["name"] != "Test Project" {
		t.Fatalf("expected name 'Test Project', got %v", body["name"])
	}
}

func TestCreateProject_ValidationError(t *testing.T) {
	token := getAuthToken(t)

	resp := doRequest("POST", "/projects", map[string]string{
		"name": "",
	}, token)

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestListProjects(t *testing.T) {
	token := getAuthToken(t)

	// Create a project first
	doRequest("POST", "/projects", map[string]string{
		"name": "List Test Project",
	}, token)

	resp := doRequest("GET", "/projects", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	body := parseJSON(resp)
	data, ok := body["data"].([]any)
	if !ok {
		t.Fatal("expected data array in response")
	}
	if len(data) < 1 {
		t.Fatal("expected at least one project")
	}
}

func TestGetProject(t *testing.T) {
	token := getAuthToken(t)

	// Create a project
	resp := doRequest("POST", "/projects", map[string]string{
		"name": "Get Test Project",
	}, token)
	body := parseJSON(resp)
	projectID := body["id"].(string)

	// Get it
	resp = doRequest("GET", "/projects/"+projectID, nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	body = parseJSON(resp)
	if body["name"] != "Get Test Project" {
		t.Fatalf("expected 'Get Test Project', got %v", body["name"])
	}
}

func TestUpdateProject_OwnerOnly(t *testing.T) {
	ownerToken := getAuthToken(t)
	otherToken := getAuthToken(t)

	// Create with owner
	resp := doRequest("POST", "/projects", map[string]string{
		"name": "Owner Project",
	}, ownerToken)
	body := parseJSON(resp)
	projectID := body["id"].(string)

	// Update with other user → 403
	resp = doRequest("PATCH", "/projects/"+projectID, map[string]string{
		"name": "Hijacked",
	}, otherToken)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", resp.StatusCode)
	}

	// Update with owner → 200
	resp = doRequest("PATCH", "/projects/"+projectID, map[string]string{
		"name": "Updated Name",
	}, ownerToken)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestDeleteProject(t *testing.T) {
	token := getAuthToken(t)

	resp := doRequest("POST", "/projects", map[string]string{
		"name": "Delete Me",
	}, token)
	body := parseJSON(resp)
	projectID := body["id"].(string)

	// Delete
	resp = doRequest("DELETE", "/projects/"+projectID, nil, token)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", resp.StatusCode)
	}

	// Verify deleted
	resp = doRequest("GET", "/projects/"+projectID, nil, token)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 after delete, got %d", resp.StatusCode)
	}
}
