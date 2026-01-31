package eodhd

import (
	"fmt"
	"strconv"
)

// IntradayQuote represents a single intraday quote.
type IntradayQuote struct {
	Datetime  string  `json:"datetime"`
	Gmtoffset int     `json:"gmtoffset"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	Volume    int64   `json:"volume"`
}

// IntradayParams contains optional parameters for intraday historical data requests.
type IntradayParams struct {
	// Interval is the data interval: "1m", "5m", "1h"
	Interval string
	// From is the start time as Unix timestamp
	From int64
	// To is the end time as Unix timestamp
	To int64
}

// GetIntradayHistoricalData retrieves intraday historical stock market data.
//
// Parameters:
//   - symbol: The ticker symbol (e.g., "AAPL")
//   - exchange: The exchange code (e.g., "US")
//   - params: Parameters for filtering the data (interval is required)
//
// Example:
//
//	params := eodhd.IntradayParams{
//		Interval: "5m",
//		From:     1704067200, // Unix timestamp for 2024-01-01
//		To:       1704153600, // Unix timestamp for 2024-01-02
//	}
//	data, err := client.GetIntradayHistoricalData("AAPL", "US", params)
//	if err != nil {
//		log.Fatal(err)
//	}
//	for _, quote := range data {
//		fmt.Printf("%s: Open=%.2f, Close=%.2f, Volume=%d\n",
//			quote.Datetime, quote.Open, quote.Close, quote.Volume)
//	}
//
// API Documentation: https://eodhd.com/financial-apis/intraday-historical-data-api/
func (c *Client) GetIntradayHistoricalData(symbol, exchange string, params IntradayParams) ([]IntradayQuote, error) {
	if symbol == "" {
		return nil, fmt.Errorf("symbol cannot be empty")
	}
	if exchange == "" {
		return nil, fmt.Errorf("exchange cannot be empty")
	}
	if params.Interval == "" {
		return nil, fmt.Errorf("interval is required")
	}

	validIntervals := map[string]bool{"1m": true, "5m": true, "1h": true}
	if !validIntervals[params.Interval] {
		return nil, fmt.Errorf("invalid interval: must be '1m', '5m', or '1h'")
	}

	endpoint := fmt.Sprintf("/intraday/%s.%s", symbol, exchange)

	queryParams := make(map[string]string)
	queryParams["interval"] = params.Interval

	if params.From > 0 {
		queryParams["from"] = strconv.FormatInt(params.From, 10)
	}
	if params.To > 0 {
		queryParams["to"] = strconv.FormatInt(params.To, 10)
	}

	body, err := c.get(endpoint, queryParams)
	if err != nil {
		return nil, err
	}

	var quotes []IntradayQuote
	if err := c.unmarshalResponse(body, &quotes); err != nil {
		return nil, err
	}

	return quotes, nil
}
