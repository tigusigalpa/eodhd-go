# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-01-31

### Added
- Initial release of EODHD Go client library
- End-of-Day (EOD) historical data API support
- Intraday historical data API support (1m, 5m, 1h intervals)
- Fundamental data API support with comprehensive company information
- Type-safe Go structs for all API responses
- Comprehensive unit tests with mock HTTP servers
- Three example applications (basic, intraday, portfolio)
- Detailed documentation and README
- Makefile for common development tasks
- MIT License

### Features
- **Client**: Configurable HTTP client with custom timeouts
- **EOD Data**: Daily, weekly, and monthly historical prices
- **Intraday Data**: Minute and hourly price data with Unix timestamp support
- **Fundamental Data**: 
  - General company information
  - Financial highlights and ratios
  - Valuation metrics
  - Share statistics
  - Technical indicators
  - Dividends and splits history
  - Analyst ratings
  - Institutional holders
  - Insider transactions
  - ESG scores
  - Earnings data
  - Financial statements (balance sheet, income statement, cash flow)
- **Error Handling**: Comprehensive error messages and validation
- **Testing**: Full test coverage with httptest mocks

### Documentation
- Complete API reference in README
- Godoc comments for all public types and functions
- Usage examples for all major features
- Installation and quick start guide
- Best practices for error handling and API key management

[1.0.0]: https://github.com/tigusigalpa/eodhd-go/releases/tag/v1.0.0
