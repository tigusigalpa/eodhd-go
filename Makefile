.PHONY: test build fmt lint clean examples help

help:
	@echo "Available targets:"
	@echo "  test       - Run all tests"
	@echo "  build      - Build the package"
	@echo "  fmt        - Format code with gofmt"
	@echo "  lint       - Run go vet"
	@echo "  clean      - Remove build artifacts"
	@echo "  examples   - Run example programs"
	@echo "  coverage   - Generate test coverage report"

test:
	go test -v -race ./...

coverage:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

build:
	go build ./...

fmt:
	go fmt ./...

lint:
	go vet ./...

clean:
	rm -f coverage.out coverage.html

examples:
	@echo "Note: Set EODHD_API_KEY environment variable before running examples"
	@echo ""
	@echo "Run examples with:"
	@echo "  cd examples/basic && go run main.go"
	@echo "  cd examples/intraday && go run main.go"
	@echo "  cd examples/portfolio && go run main.go"
