package tests

import (
	"net/http"
	"testing"
)

func createProjectAndGetID(t *testing.T, token string) string {
	t.Helper()
	resp := doRequest("POST", "/projects", map[string]string{
		"name": "Task Test Project",
	}, token)
	body := parseJSON(resp)
	id, ok := body["id"].(string)
	if !ok {
		t.Fatal("failed to create project for task tests")
	}
	return id
}

func TestCreateTask_Success(t *testing.T) {
	token := getAuthToken(t)
	projectID := createProjectAndGetID(t, token)

	resp := doRequest("POST", "/projects/"+projectID+"/tasks", map[string]any{
		"title":    "Test Task",
		"priority": "high",
	}, token)

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}

	body := parseJSON(resp)
	if body["title"] != "Test Task" {
		t.Fatalf("expected title 'Test Task', got %v", body["title"])
	}
	if body["status"] != "todo" {
		t.Fatalf("expected default status 'todo', got %v", body["status"])
	}
}

func TestListTasks_WithFilters(t *testing.T) {
	token := getAuthToken(t)
	projectID := createProjectAndGetID(t, token)

	// Create tasks with different priorities
	doRequest("POST", "/projects/"+projectID+"/tasks", map[string]any{
		"title":    "Todo Task",
		"priority": "low",
	}, token)
	doRequest("POST", "/projects/"+projectID+"/tasks", map[string]any{
		"title":    "Another Task",
		"priority": "high",
	}, token)

	// List all
	resp := doRequest("GET", "/projects/"+projectID+"/tasks", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	body := parseJSON(resp)
	data, ok := body["data"].([]any)
	if !ok {
		t.Fatal("expected data array")
	}
	if len(data) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(data))
	}

	// Filter by status
	resp = doRequest("GET", "/projects/"+projectID+"/tasks?status=todo", nil, token)
	body = parseJSON(resp)
	data, _ = body["data"].([]any)
	if len(data) != 2 {
		t.Fatalf("expected 2 todo tasks, got %d", len(data))
	}
}

func TestUpdateTask(t *testing.T) {
	token := getAuthToken(t)
	projectID := createProjectAndGetID(t, token)

	// Create task
	resp := doRequest("POST", "/projects/"+projectID+"/tasks", map[string]any{
		"title": "Update Me",
	}, token)
	body := parseJSON(resp)
	taskID := body["id"].(string)

	// Update status
	resp = doRequest("PATCH", "/tasks/"+taskID, map[string]any{
		"status":   "in_progress",
		"priority": "high",
	}, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	body = parseJSON(resp)
	if body["status"] != "in_progress" {
		t.Fatalf("expected status 'in_progress', got %v", body["status"])
	}
	if body["priority"] != "high" {
		t.Fatalf("expected priority 'high', got %v", body["priority"])
	}
}

func TestDeleteTask(t *testing.T) {
	token := getAuthToken(t)
	projectID := createProjectAndGetID(t, token)

	// Create task
	resp := doRequest("POST", "/projects/"+projectID+"/tasks", map[string]any{
		"title": "Delete Me",
	}, token)
	body := parseJSON(resp)
	taskID := body["id"].(string)

	// Delete
	resp = doRequest("DELETE", "/tasks/"+taskID, nil, token)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", resp.StatusCode)
	}
}

func TestProjectStats(t *testing.T) {
	token := getAuthToken(t)
	projectID := createProjectAndGetID(t, token)

	// Create tasks with different statuses
	doRequest("POST", "/projects/"+projectID+"/tasks", map[string]any{
		"title": "Todo",
	}, token)

	resp := doRequest("POST", "/projects/"+projectID+"/tasks", map[string]any{
		"title": "In Progress",
	}, token)
	body := parseJSON(resp)
	taskID := body["id"].(string)
	doRequest("PATCH", "/tasks/"+taskID, map[string]any{
		"status": "in_progress",
	}, token)

	resp = doRequest("POST", "/projects/"+projectID+"/tasks", map[string]any{
		"title": "Done",
	}, token)
	body = parseJSON(resp)
	taskID = body["id"].(string)
	doRequest("PATCH", "/tasks/"+taskID, map[string]any{
		"status": "done",
	}, token)

	// Get stats
	resp = doRequest("GET", "/projects/"+projectID+"/stats", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	body = parseJSON(resp)
	total, _ := body["total"].(float64)
	if total != 3 {
		t.Fatalf("expected total 3, got %v", total)
	}
}
