# EODHD Go API Client - Financial Data Integration Library

![EODHD Golang SDK](https://github.com/user-attachments/assets/a4144f17-7912-4b6a-9f1b-f9c864fa3667)

[![Go Version](https://img.shields.io/badge/Go-%3E%3D%201.21-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![GitHub](https://img.shields.io/badge/GitHub-tigusigalpa%2Feodhd--go-blue)](https://github.com/tigusigalpa/eodhd-go)

**The comprehensive Golang library for EOD Historical Data (EODHD) API integration** - Access end-of-day historical data, intraday data, fundamental data, and economic data for stocks, ETFs, mutual funds, bonds, and indices worldwide.

**📦 Package:** [pkg.go.dev/github.com/tigusigalpa/eodhd-go](https://pkg.go.dev/github.com/tigusigalpa/eodhd-go)

Perfect for building financial analysis tools, trading bots, portfolio trackers, market research platforms, and investment applications.

[Features](#-features) • [Installation](#-installation) • [Quick Start](#-quick-start) • [API Documentation](#-api-documentation) • [Examples](#-examples)

---

## 🌟 Why Choose EODHD Go Client?

This **Go financial data API library** provides enterprise-grade access to EODHD's comprehensive financial market data. Whether you're building a **stock analysis tool**, **portfolio tracker**, **trading bot**, or **financial research platform**, this library offers everything you need:

- **Complete API Coverage** - End-of-Day data, Intraday data, and Fundamental data
- **Type-Safe** - Strongly typed Go structs for all API responses
- **Production-Ready** - Comprehensive error handling and validation
- **Well-Tested** - Extensive unit tests with mock HTTP servers
- **Idiomatic Go** - Clean, readable code following Go best practices
- **Zero Dependencies** - Only uses Go standard library
- **Comprehensive Documentation** - Detailed examples and API reference

## 🚀 Features

### Core Capabilities

- ✅ **End-of-Day Historical Data** - Daily, weekly, and monthly stock prices
- ✅ **Intraday Historical Data** - 1-minute, 5-minute, and 1-hour intervals
- ✅ **Fundamental Data** - Comprehensive company financials, ratios, and metrics
- 🛡️ **Type Safety** - Strongly typed parameters and return values
- 📦 **Minimal Dependencies** - Only standard library required
- 🔄 **Flexible Configuration** - Customizable HTTP client and timeouts
- 🎨 **Clean API Design** - Intuitive, easy-to-use interface
- ⚡ **High Performance** - Efficient HTTP client with connection pooling
- 📚 **Comprehensive Documentation** - Detailed examples and API reference

### Financial Data Access

- 💰 **Price Data** - Historical and real-time price data for 70+ exchanges
- 📊 **Market Data** - Volume, open, high, low, close, adjusted close
- 📈 **Fundamental Data** - Balance sheets, income statements, cash flow
- 🔍 **Company Information** - Sector, industry, officers, description
- 📉 **Financial Ratios** - P/E, P/B, ROE, ROA, profit margins
- 💹 **Valuation Metrics** - Market cap, enterprise value, multiples
- 🎯 **Analyst Data** - Ratings, target prices, recommendations
- 👥 **Ownership Data** - Institutional holders, insider transactions
- 🌱 **ESG Scores** - Environmental, Social, and Governance metrics

## 📋 Requirements

- **Go 1.21 or higher** (supports Go 1.21, 1.22, and later)
- **Operating Systems**: Linux, macOS, Windows
- **EODHD API Key** - Get yours at [eodhd.com](https://eodhd.com/register)

## 📦 Installation

Install the EODHD Golang client using Go modules:

```bash
go get github.com/tigusigalpa/eodhd-go
```

Import in your Go application:

```go
import "github.com/tigusigalpa/eodhd-go"
```

## 🎯 Quick Start

Get up and running with the EODHD Golang client in under 60 seconds:

### Basic Usage

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/tigusigalpa/eodhd-go"
)

func main() {
    // Create a new EODHD client with your API key
    client := eodhd.NewClient("your-api-key-here")
    
    // Get end-of-day data for Apple stock
    params := eodhd.EODParams{
        From:   "2024-01-01",
        To:     "2024-01-31",
        Period: "d",
    }
    
    data, err := client.GetEODHistoricalData("AAPL", "US", params)
    if err != nil {
        log.Fatal(err)
    }
    
    for _, quote := range data {
        fmt.Printf("%s: Close=$%.2f, Volume=%d\n", 
            quote.Date, quote.Close, quote.Volume)
    }
}
```

### Custom HTTP Client

Customize the HTTP client for production environments:

```go
import (
    "net/http"
    "time"
)

// Configure custom HTTP client with timeout
httpClient := &http.Client{
    Timeout: 60 * time.Second,
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:     90 * time.Second,
    },
}

client := eodhd.NewClientWithHTTPClient("your-api-key", httpClient)
```

---

## 📘 Getting Started Guide

### Getting Your API Key

1. Visit [eodhd.com/register](https://eodhd.com/register)
2. Sign up for a free or paid account
3. Navigate to your dashboard to find your API key
4. Set it as an environment variable: `export EODHD_API_KEY=your-api-key`

### Common Use Cases

#### 1. Get End-of-Day Historical Data

Fetch historical daily stock prices:

```go
params := eodhd.EODParams{
    From:   "2024-01-01",
    To:     "2024-01-31",
    Period: "d",  // "d" (daily), "w" (weekly), "m" (monthly)
    Order:  "a",  // "a" (ascending), "d" (descending)
}

data, err := client.GetEODHistoricalData("AAPL", "US", params)
if err != nil {
    log.Fatal(err)
}

for _, quote := range data {
    fmt.Printf("%s: Open=$%.2f, High=$%.2f, Low=$%.2f, Close=$%.2f, Volume=%d\n",
        quote.Date, quote.Open, quote.High, quote.Low, quote.Close, quote.Volume)
}
```

#### 2. Get Intraday Historical Data

Retrieve intraday data for technical analysis:

```go
params := eodhd.IntradayParams{
    Interval: "5m",  // "1m", "5m", "1h"
    From:     1704067200, // Unix timestamp
    To:       1704153600, // Unix timestamp
}

data, err := client.GetIntradayHistoricalData("AAPL", "US", params)
if err != nil {
    log.Fatal(err)
}

for _, quote := range data {
    fmt.Printf("%s: Close=$%.2f, Volume=%d\n",
        quote.Datetime, quote.Close, quote.Volume)
}
```

#### 3. Get Fundamental Data

Access comprehensive company fundamentals:

```go
data, err := client.GetFundamentalData("AAPL", "US")
if err != nil {
    log.Fatal(err)
}

// General information
fmt.Printf("Company: %s\n", data.General.Name)
fmt.Printf("Sector: %s\n", data.General.Sector)
fmt.Printf("Industry: %s\n", data.General.Industry)
fmt.Printf("Description: %s\n", data.General.Description)

// Financial highlights
fmt.Printf("Market Cap: $%.2f billion\n", data.Highlights.MarketCapitalization/1e9)
fmt.Printf("P/E Ratio: %.2f\n", data.Highlights.PERatio)
fmt.Printf("Dividend Yield: %.2f%%\n", data.Highlights.DividendYield*100)
fmt.Printf("EPS: $%.2f\n", data.Highlights.EarningsShare)

// Valuation metrics
fmt.Printf("Forward P/E: %.2f\n", data.Valuation.ForwardPE)
fmt.Printf("Price/Sales: %.2f\n", data.Valuation.PriceSalesTTM)
fmt.Printf("Price/Book: %.2f\n", data.Valuation.PriceBookMRQ)
```

### Error Handling Best Practices

Always implement proper error handling in production code:

```go
data, err := client.GetEODHistoricalData("AAPL", "US", params)
if err != nil {
    log.Printf("EODHD API error: %v", err)
    // Implement retry logic or fallback mechanism
    return
}
```

---

## 📖 API Documentation

### Complete API Reference

The EODHD Go client provides access to major financial data endpoints:

- **[End-of-Day Data](#end-of-day-historical-data)** - Daily, weekly, and monthly price data
- **[Intraday Data](#intraday-historical-data)** - Minute and hourly price data
- **[Fundamental Data](#fundamental-data)** - Company financials and metrics

---

### End-of-Day Historical Data

Get historical end-of-day stock market data.

#### Method Signature

```go
func (c *Client) GetEODHistoricalData(symbol, exchange string, params EODParams) ([]EODQuote, error)
```

#### Parameters

- `symbol` (string, required): The ticker symbol (e.g., "AAPL")
- `exchange` (string, required): The exchange code (e.g., "US")
- `params` (EODParams): Optional parameters

#### EODParams Structure

```go
type EODParams struct {
    From   string  // Start date in YYYY-MM-DD format
    To     string  // End date in YYYY-MM-DD format
    Period string  // "d" (daily), "w" (weekly), "m" (monthly)
    Order  string  // "a" (ascending), "d" (descending)
}
```

#### Response Structure

```go
type EODQuote struct {
    Date          string  // Date in YYYY-MM-DD format
    Open          float64 // Opening price
    High          float64 // Highest price
    Low           float64 // Lowest price
    Close         float64 // Closing price
    AdjustedClose float64 // Adjusted closing price
    Volume        int64   // Trading volume
}
```

#### Example

```go
params := eodhd.EODParams{
    From:   "2024-01-01",
    To:     "2024-01-31",
    Period: "d",
    Order:  "a",
}

data, err := client.GetEODHistoricalData("AAPL", "US", params)
if err != nil {
    log.Fatal(err)
}

for _, quote := range data {
    fmt.Printf("%s: Close=$%.2f\n", quote.Date, quote.Close)
}
```

---

### Intraday Historical Data

Get intraday historical stock market data.

#### Method Signature

```go
func (c *Client) GetIntradayHistoricalData(symbol, exchange string, params IntradayParams) ([]IntradayQuote, error)
```

#### Parameters

- `symbol` (string, required): The ticker symbol (e.g., "AAPL")
- `exchange` (string, required): The exchange code (e.g., "US")
- `params` (IntradayParams, required): Parameters including interval

#### IntradayParams Structure

```go
type IntradayParams struct {
    Interval string  // Required: "1m", "5m", "1h"
    From     int64   // Optional: Start time as Unix timestamp
    To       int64   // Optional: End time as Unix timestamp
}
```

#### Response Structure

```go
type IntradayQuote struct {
    Datetime  string  // Datetime in YYYY-MM-DD HH:MM:SS format
    Gmtoffset int     // GMT offset in seconds
    Open      float64 // Opening price
    High      float64 // Highest price
    Low       float64 // Lowest price
    Close     float64 // Closing price
    Volume    int64   // Trading volume
}
```

#### Example

```go
params := eodhd.IntradayParams{
    Interval: "5m",
    From:     1704067200, // Unix timestamp
    To:       1704153600, // Unix timestamp
}

data, err := client.GetIntradayHistoricalData("AAPL", "US", params)
if err != nil {
    log.Fatal(err)
}

for _, quote := range data {
    fmt.Printf("%s: Close=$%.2f, Volume=%d\n",
        quote.Datetime, quote.Close, quote.Volume)
}
```

---

### Fundamental Data

Get comprehensive fundamental data for stocks, ETFs, mutual funds, and indices.

#### Method Signature

```go
func (c *Client) GetFundamentalData(symbol, exchange string) (*FundamentalData, error)
```

#### Parameters

- `symbol` (string, required): The ticker symbol (e.g., "AAPL")
- `exchange` (string, required): The exchange code (e.g., "US")

#### Response Structure

The `FundamentalData` structure contains extensive information organized into logical sections:

```go
type FundamentalData struct {
    General             General             // Company information
    Highlights          Highlights          // Key financial metrics
    Valuation           Valuation           // Valuation ratios
    SharesStats         SharesStats         // Share statistics
    Technicals          Technicals          // Technical indicators
    SplitsDividends     SplitsDividends     // Dividends and splits
    AnalystRatings      AnalystRatings      // Analyst recommendations
    Holders             Holders             // Institutional holders
    InsiderTransactions InsiderTransactions // Insider trading
    ESGScores           ESGScores           // ESG ratings
    OutstandingShares   OutstandingShares   // Historical shares
    Earnings            Earnings            // Earnings data
    Financials          Financials          // Financial statements
}
```

#### Key Sections

**General Information**
```go
data.General.Name              // Company name
data.General.Sector            // Business sector
data.General.Industry          // Industry classification
data.General.Description       // Company description
data.General.FullTimeEmployees // Number of employees
```

**Financial Highlights**
```go
data.Highlights.MarketCapitalization // Market cap
data.Highlights.PERatio              // P/E ratio
data.Highlights.DividendYield        // Dividend yield
data.Highlights.EarningsShare        // EPS
data.Highlights.ProfitMargin         // Profit margin
```

**Valuation Metrics**
```go
data.Valuation.ForwardPE           // Forward P/E
data.Valuation.PriceSalesTTM       // Price/Sales
data.Valuation.PriceBookMRQ        // Price/Book
data.Valuation.EnterpriseValue     // Enterprise value
```

#### Example

```go
data, err := client.GetFundamentalData("AAPL", "US")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Company: %s\n", data.General.Name)
fmt.Printf("Sector: %s\n", data.General.Sector)
fmt.Printf("Market Cap: $%.2f billion\n", data.Highlights.MarketCapitalization/1e9)
fmt.Printf("P/E Ratio: %.2f\n", data.Highlights.PERatio)
```

---

## 💡 Examples

### Building a Stock Portfolio Tracker

Track your portfolio value with real-time data:

```go
package main

import (
    "fmt"
    "log"
    "os"
    
    "github.com/tigusigalpa/eodhd-go"
)

type Position struct {
    Symbol   string
    Exchange string
    Shares   float64
}

func main() {
    client := eodhd.NewClient(os.Getenv("EODHD_API_KEY"))
    
    portfolio := []Position{
        {Symbol: "AAPL", Exchange: "US", Shares: 10},
        {Symbol: "MSFT", Exchange: "US", Shares: 15},
        {Symbol: "GOOGL", Exchange: "US", Shares: 5},
    }
    
    totalValue := 0.0
    
    for _, position := range portfolio {
        data, err := client.GetEODHistoricalData(
            position.Symbol, 
            position.Exchange, 
            eodhd.EODParams{Order: "d"},
        )
        if err != nil {
            log.Printf("Error: %v", err)
            continue
        }
        
        if len(data) > 0 {
            latestPrice := data[0].Close
            positionValue := latestPrice * position.Shares
            totalValue += positionValue
            
            fmt.Printf("%s: %.0f shares @ $%.2f = $%.2f\n",
                position.Symbol, position.Shares, latestPrice, positionValue)
        }
    }
    
    fmt.Printf("\nTotal Portfolio Value: $%.2f\n", totalValue)
}
```

### Running the Examples

The package includes production-ready example applications:

```bash
# Set your API key
export EODHD_API_KEY=your-api-key-here

# Basic example - EOD and fundamental data
cd examples/basic && go run main.go

# Intraday example - Minute-level price data
cd examples/intraday && go run main.go

# Portfolio tracker - Multi-stock portfolio analysis
cd examples/portfolio && go run main.go
```

---

## 🧪 Testing and Quality Assurance

Run the comprehensive test suite:

```bash
# Run all tests
go test ./...

# Run tests with coverage report
go test -v -race -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run tests with verbose output
go test -v ./...

# Use Makefile for convenience
make test
make coverage
```

### Building the Package

```bash
# Build the package
go build ./...

# Format code
go fmt ./...

# Run linter
go vet ./...

# Or use Makefile
make build
make fmt
make lint
```

---

## 🤝 Contributing

We welcome contributions from the financial technology and Go developer community! Whether you're fixing bugs, adding new features, improving documentation, or creating examples, your help is appreciated.

### How to Contribute

1. **Fork the repository** on GitHub
2. **Create your feature branch**: `git checkout -b feature/amazing-feature`
3. **Make your changes** with clear, well-documented code
4. **Add tests** for new functionality
5. **Run the test suite**: `make test`
6. **Commit your changes**: `git commit -m 'Add financial analysis feature'`
7. **Push to your branch**: `git push origin feature/amazing-feature`
8. **Open a Pull Request** with a clear description

---

## 🔒 Security and API Key Management

### Protecting Your API Keys

Always protect your API keys:

```go
// ✅ Good: Use environment variables
apiKey := os.Getenv("EODHD_API_KEY")
client := eodhd.NewClient(apiKey)

// ❌ Bad: Never hardcode API keys
// client := eodhd.NewClient("hardcoded-key-here")
```

### Reporting Security Issues

If you discover security vulnerabilities, please email **sovletig@gmail.com** directly instead of using the public issue tracker.

---

## 📄 License

The MIT License (MIT). Please see [License File](LICENSE) for more information.

---

## 🙏 Credits and Acknowledgments

- **Author**: [Igor Sazonov](https://github.com/tigusigalpa) - Go financial software developer
- **Email**: sovletig@gmail.com
- **EODHD**: [eodhd.com](https://eodhd.com) - Financial data provider
- **Community**: Go developers and financial technology enthusiasts worldwide

---

## 🔗 Useful Links and Resources

### Project Resources

- **GitHub Repository**: [github.com/tigusigalpa/eodhd-go](https://github.com/tigusigalpa/eodhd-go)
- **Issue Tracker**: [Report bugs and request features](https://github.com/tigusigalpa/eodhd-go/issues)
- **Go Package**: [pkg.go.dev/github.com/tigusigalpa/eodhd-go](https://pkg.go.dev/github.com/tigusigalpa/eodhd-go)

### EODHD Resources

- **EODHD API Documentation**: [eodhd.com/financial-apis](https://eodhd.com/financial-apis/)
- **EODHD Website**: [eodhd.com](https://eodhd.com)
- **Get API Key**: [eodhd.com/register](https://eodhd.com/register)

### Go Resources

- **Go Documentation**: [golang.org/doc](https://golang.org/doc)
- **Go Modules**: [Go dependency management](https://go.dev/ref/mod)

---

## 📊 Use Cases and Applications

This Go library is perfect for building:

- 📈 **Stock Analysis Tools** - Technical and fundamental analysis platforms
- 💼 **Portfolio Management Apps** - Track and analyze investments
- 📊 **Financial Dashboards** - Real-time market data visualization
- 🤖 **Trading Bots** - Automated trading systems
- 📱 **Mobile Apps** - iOS and Android financial apps with Go backends
- 🌐 **Web Services** - RESTful APIs for financial data
- 📉 **Backtesting Systems** - Historical data analysis for strategies
- 🔔 **Alert Systems** - Price and volume monitoring
- 📚 **Research Platforms** - Academic and professional research tools
- 💹 **Investment Tools** - Screening, analysis, and reporting

---

## 🏷️ Keywords

Go financial API, EODHD Go client, stock market data Go, historical stock prices Go, intraday data Go, fundamental analysis Go, financial data library, Go trading bot, portfolio tracker Go, stock API Go, financial analysis Go, market data Go, Go finance library

---

<div align="center">

**[⬆ back to top](#eodhd-go-api-client---financial-data-integration-library)**

</div>
