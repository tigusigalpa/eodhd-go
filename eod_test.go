package eodhd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetEODHistoricalData_Success(t *testing.T) {
	mockResponse := []EODQuote{
		{
			Date:          "2024-01-01",
			Open:          150.0,
			High:          155.0,
			Low:           149.0,
			Close:         154.0,
			AdjustedClose: 154.0,
			Volume:        1000000,
		},
		{
			Date:          "2024-01-02",
			Open:          154.0,
			High:          158.0,
			Low:           153.0,
			Close:         157.0,
			AdjustedClose: 157.0,
			Volume:        1200000,
		},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !contains(r.URL.Path, "/eod/AAPL.US") {
			t.Errorf("Expected path to contain /eod/AAPL.US, got %s", r.URL.Path)
		}

		query := r.URL.Query()
		if query.Get("from") != "2024-01-01" {
			t.Errorf("Expected from=2024-01-01, got %s", query.Get("from"))
		}
		if query.Get("to") != "2024-01-31" {
			t.Errorf("Expected to=2024-01-31, got %s", query.Get("to"))
		}
		if query.Get("period") != "d" {
			t.Errorf("Expected period=d, got %s", query.Get("period"))
		}
		if query.Get("order") != "a" {
			t.Errorf("Expected order=a, got %s", query.Get("order"))
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(mockResponse)
	}))
	defer server.Close()

	client := NewClient("test-key")
	client.SetBaseURL(server.URL)

	params := EODParams{
		From:   "2024-01-01",
		To:     "2024-01-31",
		Period: "d",
		Order:  "a",
	}

	quotes, err := client.GetEODHistoricalData("AAPL", "US", params)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(quotes) != 2 {
		t.Fatalf("Expected 2 quotes, got %d", len(quotes))
	}

	if quotes[0].Date != "2024-01-01" {
		t.Errorf("Expected date 2024-01-01, got %s", quotes[0].Date)
	}
	if quotes[0].Close != 154.0 {
		t.Errorf("Expected close 154.0, got %f", quotes[0].Close)
	}
	if quotes[0].Volume != 1000000 {
		t.Errorf("Expected volume 1000000, got %d", quotes[0].Volume)
	}
}

func TestGetEODHistoricalData_EmptySymbol(t *testing.T) {
	client := NewClient("test-key")

	_, err := client.GetEODHistoricalData("", "US", EODParams{})
	if err == nil {
		t.Fatal("Expected error for empty symbol, got nil")
	}

	if !contains(err.Error(), "symbol cannot be empty") {
		t.Errorf("Expected error about empty symbol, got %v", err)
	}
}

func TestGetEODHistoricalData_EmptyExchange(t *testing.T) {
	client := NewClient("test-key")

	_, err := client.GetEODHistoricalData("AAPL", "", EODParams{})
	if err == nil {
		t.Fatal("Expected error for empty exchange, got nil")
	}

	if !contains(err.Error(), "exchange cannot be empty") {
		t.Errorf("Expected error about empty exchange, got %v", err)
	}
}

func TestGetEODHistoricalData_InvalidPeriod(t *testing.T) {
	client := NewClient("test-key")

	params := EODParams{
		Period: "invalid",
	}

	_, err := client.GetEODHistoricalData("AAPL", "US", params)
	if err == nil {
		t.Fatal("Expected error for invalid period, got nil")
	}

	if !contains(err.Error(), "invalid period") {
		t.Errorf("Expected error about invalid period, got %v", err)
	}
}

func TestGetEODHistoricalData_InvalidOrder(t *testing.T) {
	client := NewClient("test-key")

	params := EODParams{
		Order: "invalid",
	}

	_, err := client.GetEODHistoricalData("AAPL", "US", params)
	if err == nil {
		t.Fatal("Expected error for invalid order, got nil")
	}

	if !contains(err.Error(), "invalid order") {
		t.Errorf("Expected error about invalid order, got %v", err)
	}
}

func TestGetEODHistoricalData_ValidPeriods(t *testing.T) {
	validPeriods := []string{"d", "w", "m"}

	for _, period := range validPeriods {
		t.Run("Period_"+period, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("[]"))
			}))
			defer server.Close()

			client := NewClient("test-key")
			client.SetBaseURL(server.URL)

			params := EODParams{Period: period}
			_, err := client.GetEODHistoricalData("AAPL", "US", params)
			if err != nil {
				t.Errorf("Expected no error for period %s, got %v", period, err)
			}
		})
	}
}

func TestGetEODHistoricalData_ValidOrders(t *testing.T) {
	validOrders := []string{"a", "d"}

	for _, order := range validOrders {
		t.Run("Order_"+order, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("[]"))
			}))
			defer server.Close()

			client := NewClient("test-key")
			client.SetBaseURL(server.URL)

			params := EODParams{Order: order}
			_, err := client.GetEODHistoricalData("AAPL", "US", params)
			if err != nil {
				t.Errorf("Expected no error for order %s, got %v", order, err)
			}
		})
	}
}
