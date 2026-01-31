package eodhd

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	apiKey := "test-api-key"
	client := NewClient(apiKey)

	if client.apiKey != apiKey {
		t.Errorf("Expected API key %s, got %s", apiKey, client.apiKey)
	}

	if client.httpClient == nil {
		t.Error("Expected HTTP client to be initialized")
	}

	if client.baseURL != BaseURL {
		t.Errorf("Expected base URL %s, got %s", BaseURL, client.baseURL)
	}
}

func TestNewClientWithHTTPClient(t *testing.T) {
	apiKey := "test-api-key"
	customClient := &http.Client{
		Timeout: 60 * time.Second,
	}

	client := NewClientWithHTTPClient(apiKey, customClient)

	if client.apiKey != apiKey {
		t.Errorf("Expected API key %s, got %s", apiKey, client.apiKey)
	}

	if client.httpClient != customClient {
		t.Error("Expected custom HTTP client to be used")
	}

	if client.httpClient.Timeout != 60*time.Second {
		t.Errorf("Expected timeout 60s, got %v", client.httpClient.Timeout)
	}
}

func TestSetBaseURL(t *testing.T) {
	client := NewClient("test-key")
	customURL := "https://custom.api.com"

	client.SetBaseURL(customURL)

	if client.baseURL != customURL {
		t.Errorf("Expected base URL %s, got %s", customURL, client.baseURL)
	}
}

func TestBuildURL(t *testing.T) {
	client := NewClient("test-api-key")

	tests := []struct {
		name     string
		endpoint string
		params   map[string]string
		contains []string
	}{
		{
			name:     "Basic endpoint",
			endpoint: "/eod/AAPL.US",
			params:   nil,
			contains: []string{"/eod/AAPL.US", "api_token=test-api-key", "fmt=json"},
		},
		{
			name:     "With parameters",
			endpoint: "/eod/AAPL.US",
			params:   map[string]string{"from": "2024-01-01", "to": "2024-01-31"},
			contains: []string{"/eod/AAPL.US", "api_token=test-api-key", "fmt=json", "from=2024-01-01", "to=2024-01-31"},
		},
		{
			name:     "Empty parameter values",
			endpoint: "/eod/AAPL.US",
			params:   map[string]string{"from": "2024-01-01", "to": ""},
			contains: []string{"/eod/AAPL.US", "api_token=test-api-key", "fmt=json", "from=2024-01-01"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := client.buildURL(tt.endpoint, tt.params)

			for _, substr := range tt.contains {
				if !contains(url, substr) {
					t.Errorf("Expected URL to contain %s, got %s", substr, url)
				}
			}
		})
	}
}

func TestGet_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("Expected GET request, got %s", r.Method)
		}

		if r.Header.Get("Accept") != "application/json" {
			t.Errorf("Expected Accept header to be application/json")
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	}))
	defer server.Close()

	client := NewClient("test-key")
	client.SetBaseURL(server.URL)

	body, err := client.get("/test", nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := `{"status":"ok"}`
	if string(body) != expected {
		t.Errorf("Expected body %s, got %s", expected, string(body))
	}
}

func TestGet_ErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"message":"Invalid request"}`))
	}))
	defer server.Close()

	client := NewClient("test-key")
	client.SetBaseURL(server.URL)

	_, err := client.get("/test", nil)
	if err == nil {
		t.Fatal("Expected error, got nil")
	}

	if !contains(err.Error(), "Invalid request") {
		t.Errorf("Expected error message to contain 'Invalid request', got %v", err)
	}
}

func TestGet_NetworkError(t *testing.T) {
	client := NewClient("test-key")
	client.SetBaseURL("http://invalid-url-that-does-not-exist.local")

	_, err := client.get("/test", nil)
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
