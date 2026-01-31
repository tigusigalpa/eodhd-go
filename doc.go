// Package eodhd provides a Go client library for the EOD Historical Data (EODHD) API.
//
// EODHD is a comprehensive financial data provider offering end-of-day historical data,
// intraday data, fundamental data, and economic data for stocks, ETFs, mutual funds,
// bonds, and indices worldwide.
//
// # Installation
//
// Install the package using go get:
//
//	go get github.com/tigusigalpa/eodhd-go
//
// # Quick Start
//
// Create a new client with your API key:
//
//	import "github.com/tigusigalpa/eodhd-go"
//
//	client := eodhd.NewClient("your-api-key-here")
//
// # Getting End-of-Day Historical Data
//
//	params := eodhd.EODParams{
//		From:   "2024-01-01",
//		To:     "2024-01-31",
//		Period: "d",
//	}
//	data, err := client.GetEODHistoricalData("AAPL", "US", params)
//	if err != nil {
//		log.Fatal(err)
//	}
//
// # Getting Intraday Data
//
//	params := eodhd.IntradayParams{
//		Interval: "5m",
//		From:     1704067200, // Unix timestamp
//		To:       1704153600, // Unix timestamp
//	}
//	data, err := client.GetIntradayHistoricalData("AAPL", "US", params)
//	if err != nil {
//		log.Fatal(err)
//	}
//
// # Getting Fundamental Data
//
//	data, err := client.GetFundamentalData("AAPL", "US")
//	if err != nil {
//		log.Fatal(err)
//	}
//
// # Custom HTTP Client
//
// You can provide a custom HTTP client for advanced configuration:
//
//	httpClient := &http.Client{
//		Timeout: 60 * time.Second,
//	}
//	client := eodhd.NewClientWithHTTPClient("your-api-key", httpClient)
//
// # API Documentation
//
// For more information about the EODHD API, visit:
// https://eodhd.com/financial-apis/
//
// # Author
//
// Igor Sazonov (sovletig@gmail.com)
// GitHub: https://github.com/tigusigalpa/eodhd-go
package eodhd
