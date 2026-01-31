# Contributing to EODHD Go Client

Thank you for your interest in contributing to the EODHD Go client library! This document provides guidelines and instructions for contributing.

## Code of Conduct

This project adheres to a code of conduct that all contributors are expected to follow. Please be respectful and constructive in all interactions.

## How to Contribute

### Reporting Bugs

If you find a bug, please create an issue on GitHub with:

- A clear, descriptive title
- Steps to reproduce the issue
- Expected behavior
- Actual behavior
- Go version and operating system
- Code samples if applicable

### Suggesting Enhancements

Enhancement suggestions are welcome! Please create an issue with:

- A clear, descriptive title
- Detailed description of the proposed feature
- Use cases and benefits
- Example code showing how it would work

### Pull Requests

1. **Fork the repository** and create your branch from `main`
2. **Make your changes** following the coding standards below
3. **Add tests** for any new functionality
4. **Update documentation** including README and Godoc comments
5. **Run tests** to ensure everything passes: `make test`
6. **Format your code**: `make fmt`
7. **Run linter**: `make lint`
8. **Commit your changes** with clear, descriptive commit messages
9. **Push to your fork** and submit a pull request

## Coding Standards

### Go Style

- Follow [Effective Go](https://golang.org/doc/effective_go.html) guidelines
- Use `gofmt` for code formatting
- Use `go vet` to catch common errors
- Write idiomatic Go code

### Documentation

- Add Godoc comments for all exported types, functions, and methods
- Include usage examples in documentation
- Keep README.md up to date
- Document any breaking changes

### Testing

- Write unit tests for all new functionality
- Use `httptest` for mocking HTTP requests
- Aim for high test coverage
- Test edge cases and error conditions
- Use table-driven tests where appropriate

### Commit Messages

- Use clear, descriptive commit messages
- Start with a verb in present tense (e.g., "Add", "Fix", "Update")
- Reference issue numbers when applicable
- Keep the first line under 72 characters

Example:
```
Add support for exchange list API

- Implement GetExchangeList method
- Add Exchange struct for response
- Add unit tests with mock server
- Update README with usage example

Fixes #123
```

## Development Setup

### Prerequisites

- Go 1.21 or higher
- Git

### Setup

1. Clone your fork:
```bash
git clone https://github.com/YOUR_USERNAME/eodhd-go.git
cd eodhd-go
```

2. Add upstream remote:
```bash
git remote add upstream https://github.com/tigusigalpa/eodhd-go.git
```

3. Create a branch:
```bash
git checkout -b feature/my-feature
```

### Running Tests

```bash
# Run all tests
make test

# Run tests with coverage
make coverage

# Run specific test
go test -v -run TestGetEODHistoricalData
```

### Building

```bash
# Build the package
make build

# Format code
make fmt

# Run linter
make lint
```

## Adding New API Endpoints

When adding support for new EODHD API endpoints:

1. **Create a new file** for the endpoint (e.g., `exchanges.go`)
2. **Define structs** for request parameters and responses
3. **Implement the method** on the `Client` type
4. **Add validation** for required parameters
5. **Write comprehensive tests** in a corresponding `_test.go` file
6. **Update documentation** in README.md
7. **Add an example** in the `examples/` directory if applicable

### Example Structure

```go
// exchanges.go

// Exchange represents an exchange in the EODHD system.
type Exchange struct {
    Name         string `json:"Name"`
    Code         string `json:"Code"`
    OperatingMIC string `json:"OperatingMIC"`
    Country      string `json:"Country"`
    Currency     string `json:"Currency"`
}

// GetExchangeList retrieves a list of all supported exchanges.
//
// Example:
//
//  exchanges, err := client.GetExchangeList()
//  if err != nil {
//      log.Fatal(err)
//  }
//  for _, exchange := range exchanges {
//      fmt.Printf("%s (%s)\n", exchange.Name, exchange.Code)
//  }
//
// API Documentation: https://eodhd.com/financial-apis/exchanges-api-list-of-tickers-and-trading-hours/
func (c *Client) GetExchangeList() ([]Exchange, error) {
    endpoint := "/exchanges-list"
    
    body, err := c.get(endpoint, nil)
    if err != nil {
        return nil, err
    }
    
    var exchanges []Exchange
    if err := c.unmarshalResponse(body, &exchanges); err != nil {
        return nil, err
    }
    
    return exchanges, nil
}
```

## Questions?

If you have questions about contributing, feel free to:

- Open an issue on GitHub
- Email the maintainer at sovletig@gmail.com

## License

By contributing to this project, you agree that your contributions will be licensed under the MIT License.

Thank you for contributing to EODHD Go Client! 🚀
