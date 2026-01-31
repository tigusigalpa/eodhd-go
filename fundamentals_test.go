package eodhd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetFundamentalData_Success(t *testing.T) {
	mockResponse := FundamentalData{
		General: General{
			Code:         "AAPL",
			Type:         "Common Stock",
			Name:         "Apple Inc",
			Exchange:     "US",
			CurrencyCode: "USD",
			CountryName:  "USA",
			Sector:       "Technology",
			Industry:     "Consumer Electronics",
			Description:  "Apple Inc. designs, manufactures, and markets smartphones, personal computers, tablets, wearables, and accessories worldwide.",
		},
		Highlights: Highlights{
			MarketCapitalization: 2500000000000,
			PERatio:              25.5,
			DividendYield:        0.005,
			EarningsShare:        6.0,
		},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !contains(r.URL.Path, "/fundamentals/AAPL.US") {
			t.Errorf("Expected path to contain /fundamentals/AAPL.US, got %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(mockResponse)
	}))
	defer server.Close()

	client := NewClient("test-key")
	client.SetBaseURL(server.URL)

	data, err := client.GetFundamentalData("AAPL", "US")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if data.General.Code != "AAPL" {
		t.Errorf("Expected code AAPL, got %s", data.General.Code)
	}
	if data.General.Name != "Apple Inc" {
		t.Errorf("Expected name Apple Inc, got %s", data.General.Name)
	}
	if data.General.Sector != "Technology" {
		t.Errorf("Expected sector Technology, got %s", data.General.Sector)
	}
	if data.Highlights.MarketCapitalization != 2500000000000 {
		t.Errorf("Expected market cap 2500000000000, got %f", data.Highlights.MarketCapitalization)
	}
	if data.Highlights.PERatio != 25.5 {
		t.Errorf("Expected P/E ratio 25.5, got %f", data.Highlights.PERatio)
	}
}

func TestGetFundamentalData_EmptySymbol(t *testing.T) {
	client := NewClient("test-key")

	_, err := client.GetFundamentalData("", "US")
	if err == nil {
		t.Fatal("Expected error for empty symbol, got nil")
	}

	if !contains(err.Error(), "symbol cannot be empty") {
		t.Errorf("Expected error about empty symbol, got %v", err)
	}
}

func TestGetFundamentalData_EmptyExchange(t *testing.T) {
	client := NewClient("test-key")

	_, err := client.GetFundamentalData("AAPL", "")
	if err == nil {
		t.Fatal("Expected error for empty exchange, got nil")
	}

	if !contains(err.Error(), "exchange cannot be empty") {
		t.Errorf("Expected error about empty exchange, got %v", err)
	}
}

func TestGetFundamentalData_ComplexStructure(t *testing.T) {
	mockResponse := FundamentalData{
		General: General{
			Code: "AAPL",
			Name: "Apple Inc",
			Officers: map[string]Officer{
				"0": {
					Name:     "Tim Cook",
					Title:    "CEO",
					YearBorn: "1960",
				},
			},
		},
		Holders: Holders{
			Institutions: map[string]Holder{
				"0": {
					Name:          "Vanguard Group Inc",
					TotalShares:   1000000000,
					CurrentShares: 1000000000,
				},
			},
		},
		Earnings: Earnings{
			History: map[string]EarningsHistory{
				"2024-01-01": {
					ReportDate:      "2024-01-01",
					EpsActual:       1.5,
					EpsEstimate:     1.4,
					SurprisePercent: 7.14,
				},
			},
		},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(mockResponse)
	}))
	defer server.Close()

	client := NewClient("test-key")
	client.SetBaseURL(server.URL)

	data, err := client.GetFundamentalData("AAPL", "US")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if data.General.Officers["0"].Name != "Tim Cook" {
		t.Errorf("Expected officer name Tim Cook, got %s", data.General.Officers["0"].Name)
	}

	if data.Holders.Institutions["0"].Name != "Vanguard Group Inc" {
		t.Errorf("Expected institution name Vanguard Group Inc, got %s", data.Holders.Institutions["0"].Name)
	}

	if data.Earnings.History["2024-01-01"].EpsActual != 1.5 {
		t.Errorf("Expected EPS actual 1.5, got %f", data.Earnings.History["2024-01-01"].EpsActual)
	}
}
