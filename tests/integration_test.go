package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/hardikbhati/taskflow/internal/config"
	"github.com/hardikbhati/taskflow/internal/database"
	"github.com/hardikbhati/taskflow/internal/handler"
	"github.com/hardikbhati/taskflow/internal/repository"
	"github.com/hardikbhati/taskflow/internal/router"
	"github.com/hardikbhati/taskflow/internal/service"
)

var (
	testServer *httptest.Server
	testToken  string
)

func TestMain(m *testing.M) {
	// Requires DATABASE_URL and JWT_SECRET env vars
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "skipping integration tests: %v\n", err)
		os.Exit(0)
	}

	pool, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "skipping integration tests: cannot connect to db: %v\n", err)
		os.Exit(0)
	}
	defer pool.Close()

	userRepo := repository.NewUserRepository(pool)
	projectRepo := repository.NewProjectRepository(pool)
	taskRepo := repository.NewTaskRepository(pool)

	authService := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.BCryptCost)
	projectService := service.NewProjectService(projectRepo)
	taskService := service.NewTaskService(taskRepo, projectRepo)

	authHandler := handler.NewAuthHandler(authService)
	projectHandler := handler.NewProjectHandler(projectService)
	taskHandler := handler.NewTaskHandler(taskService)

	r := router.New(authHandler, projectHandler, taskHandler, cfg.JWTSecret)
	testServer = httptest.NewServer(r)
	defer testServer.Close()

	os.Exit(m.Run())
}

func doRequest(method, path string, body any, token string) *http.Response {
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}

	req, _ := http.NewRequest(method, testServer.URL+path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	return resp
}

func parseJSON(resp *http.Response) map[string]any {
	var result map[string]any
	json.NewDecoder(resp.Body).Decode(&result)
	resp.Body.Close()
	return result
}
