package eodhd

// New creates a new EODHD API client with the provided API key.
// This is an alias for NewClient for convenience.
//
// Example:
//
//	client := eodhd.New("your-api-key-here")
func New(apiKey string) *Client {
	return NewClient(apiKey)
}
