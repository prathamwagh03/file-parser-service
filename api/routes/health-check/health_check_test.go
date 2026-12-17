package healthcheck_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"file-parser-service/api/routes"
)

func TestHealthEndpoint(t *testing.T) {
	router := routes.InitRoutes(nil, nil, "") // Pass nil for the queue and an empty string for the uploadDir
	request := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}

	if contentType := response.Header().Get("Content-Type"); contentType != "application/json; charset=utf-8" {
		t.Fatalf("expected JSON content type, got %q", contentType)
	}

	if body := response.Body.String(); body != "{\"status\":\"ok\"}" {
		t.Fatalf("expected health response %q, got %q", "{\"status\":\"ok\"}", body)
	}
}
