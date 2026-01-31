package eodhd

import (
	"fmt"
)

// EODQuote represents a single end-of-day quote.
type EODQuote struct {
	Date          string  `json:"date"`
	Open          float64 `json:"open"`
	High          float64 `json:"high"`
	Low           float64 `json:"low"`
	Close         float64 `json:"close"`
	AdjustedClose float64 `json:"adjusted_close"`
	Volume        int64   `json:"volume"`
}

// EODParams contains optional parameters for end-of-day historical data requests.
type EODParams struct {
	// From is the start date in YYYY-MM-DD format
	From string
	// To is the end date in YYYY-MM-DD format
	To string
	// Period is the data period: "d" (daily), "w" (weekly), "m" (monthly)
	Period string
	// Order is the sort order: "a" (ascending), "d" (descending)
	Order string
}

// GetEODHistoricalData retrieves end-of-day historical stock market data.
//
// Parameters:
//   - symbol: The ticker symbol (e.g., "AAPL")
//   - exchange: The exchange code (e.g., "US")
//   - params: Optional parameters for filtering and formatting the data
//
// Example:
//
//	params := eodhd.EODParams{
//		From:   "2024-01-01",
//		To:     "2024-01-31",
//		Period: "d",
//		Order:  "a",
//	}
//	data, err := client.GetEODHistoricalData("AAPL", "US", params)
//	if err != nil {
//		log.Fatal(err)
//	}
//	for _, quote := range data {
//		fmt.Printf("%s: Open=%.2f, Close=%.2f, Volume=%d\n",
//			quote.Date, quote.Open, quote.Close, quote.Volume)
//	}
//
// API Documentation: https://eodhd.com/financial-apis/api-for-historical-data-and-volumes/
func (c *Client) GetEODHistoricalData(symbol, exchange string, params EODParams) ([]EODQuote, error) {
	if symbol == "" {
		return nil, fmt.Errorf("symbol cannot be empty")
	}
	if exchange == "" {
		return nil, fmt.Errorf("exchange cannot be empty")
	}

	validPeriods := map[string]bool{"d": true, "w": true, "m": true}
	if params.Period != "" && !validPeriods[params.Period] {
		return nil, fmt.Errorf("invalid period: must be 'd', 'w', or 'm'")
	}

	validOrders := map[string]bool{"a": true, "d": true}
	if params.Order != "" && !validOrders[params.Order] {
		return nil, fmt.Errorf("invalid order: must be 'a' or 'd'")
	}

	endpoint := fmt.Sprintf("/eod/%s.%s", symbol, exchange)

	queryParams := make(map[string]string)
	if params.From != "" {
		queryParams["from"] = params.From
	}
	if params.To != "" {
		queryParams["to"] = params.To
	}
	if params.Period != "" {
		queryParams["period"] = params.Period
	}
	if params.Order != "" {
		queryParams["order"] = params.Order
	}

	body, err := c.get(endpoint, queryParams)
	if err != nil {
		return nil, err
	}

	var quotes []EODQuote
	if err := c.unmarshalResponse(body, &quotes); err != nil {
		return nil, err
	}

	return quotes, nil
}
