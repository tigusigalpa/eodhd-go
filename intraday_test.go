package eodhd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetIntradayHistoricalData_Success(t *testing.T) {
	mockResponse := []IntradayQuote{
		{
			Datetime:  "2024-01-01 09:30:00",
			Gmtoffset: 0,
			Open:      150.0,
			High:      151.0,
			Low:       149.5,
			Close:     150.5,
			Volume:    50000,
		},
		{
			Datetime:  "2024-01-01 09:35:00",
			Gmtoffset: 0,
			Open:      150.5,
			High:      152.0,
			Low:       150.0,
			Close:     151.5,
			Volume:    60000,
		},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !contains(r.URL.Path, "/intraday/AAPL.US") {
			t.Errorf("Expected path to contain /intraday/AAPL.US, got %s", r.URL.Path)
		}

		query := r.URL.Query()
		if query.Get("interval") != "5m" {
			t.Errorf("Expected interval=5m, got %s", query.Get("interval"))
		}
		if query.Get("from") != "1704067200" {
			t.Errorf("Expected from=1704067200, got %s", query.Get("from"))
		}
		if query.Get("to") != "1704153600" {
			t.Errorf("Expected to=1704153600, got %s", query.Get("to"))
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(mockResponse)
	}))
	defer server.Close()

	client := NewClient("test-key")
	client.SetBaseURL(server.URL)

	params := IntradayParams{
		Interval: "5m",
		From:     1704067200,
		To:       1704153600,
	}

	quotes, err := client.GetIntradayHistoricalData("AAPL", "US", params)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(quotes) != 2 {
		t.Fatalf("Expected 2 quotes, got %d", len(quotes))
	}

	if quotes[0].Datetime != "2024-01-01 09:30:00" {
		t.Errorf("Expected datetime 2024-01-01 09:30:00, got %s", quotes[0].Datetime)
	}
	if quotes[0].Close != 150.5 {
		t.Errorf("Expected close 150.5, got %f", quotes[0].Close)
	}
	if quotes[0].Volume != 50000 {
		t.Errorf("Expected volume 50000, got %d", quotes[0].Volume)
	}
}

func TestGetIntradayHistoricalData_EmptySymbol(t *testing.T) {
	client := NewClient("test-key")

	params := IntradayParams{Interval: "5m"}
	_, err := client.GetIntradayHistoricalData("", "US", params)
	if err == nil {
		t.Fatal("Expected error for empty symbol, got nil")
	}

	if !contains(err.Error(), "symbol cannot be empty") {
		t.Errorf("Expected error about empty symbol, got %v", err)
	}
}

func TestGetIntradayHistoricalData_EmptyExchange(t *testing.T) {
	client := NewClient("test-key")

	params := IntradayParams{Interval: "5m"}
	_, err := client.GetIntradayHistoricalData("AAPL", "", params)
	if err == nil {
		t.Fatal("Expected error for empty exchange, got nil")
	}

	if !contains(err.Error(), "exchange cannot be empty") {
		t.Errorf("Expected error about empty exchange, got %v", err)
	}
}

func TestGetIntradayHistoricalData_EmptyInterval(t *testing.T) {
	client := NewClient("test-key")

	params := IntradayParams{}
	_, err := client.GetIntradayHistoricalData("AAPL", "US", params)
	if err == nil {
		t.Fatal("Expected error for empty interval, got nil")
	}

	if !contains(err.Error(), "interval is required") {
		t.Errorf("Expected error about required interval, got %v", err)
	}
}

func TestGetIntradayHistoricalData_InvalidInterval(t *testing.T) {
	client := NewClient("test-key")

	params := IntradayParams{
		Interval: "invalid",
	}

	_, err := client.GetIntradayHistoricalData("AAPL", "US", params)
	if err == nil {
		t.Fatal("Expected error for invalid interval, got nil")
	}

	if !contains(err.Error(), "invalid interval") {
		t.Errorf("Expected error about invalid interval, got %v", err)
	}
}

func TestGetIntradayHistoricalData_ValidIntervals(t *testing.T) {
	validIntervals := []string{"1m", "5m", "1h"}

	for _, interval := range validIntervals {
		t.Run("Interval_"+interval, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("[]"))
			}))
			defer server.Close()

			client := NewClient("test-key")
			client.SetBaseURL(server.URL)

			params := IntradayParams{Interval: interval}
			_, err := client.GetIntradayHistoricalData("AAPL", "US", params)
			if err != nil {
				t.Errorf("Expected no error for interval %s, got %v", interval, err)
			}
		})
	}
}

func TestGetIntradayHistoricalData_OptionalTimestamps(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()

		if query.Get("from") != "" {
			t.Error("Expected from to be omitted when zero")
		}
		if query.Get("to") != "" {
			t.Error("Expected to to be omitted when zero")
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("[]"))
	}))
	defer server.Close()

	client := NewClient("test-key")
	client.SetBaseURL(server.URL)

	params := IntradayParams{
		Interval: "5m",
	}

	_, err := client.GetIntradayHistoricalData("AAPL", "US", params)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}
