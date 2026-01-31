package main

import (
	"fmt"
	"log"
	"os"

	"github.com/tigusigalpa/eodhd-go"
)

func main() {
	apiKey := os.Getenv("EODHD_API_KEY")
	if apiKey == "" {
		log.Fatal("EODHD_API_KEY environment variable is required")
	}

	client := eodhd.NewClient(apiKey)

	fmt.Println("=== EODHD Go Client - Basic Example ===\n")

	fmt.Println("1. Getting End-of-Day Historical Data for AAPL...")
	eodParams := eodhd.EODParams{
		From:   "2024-01-01",
		To:     "2024-01-31",
		Period: "d",
		Order:  "a",
	}

	eodData, err := client.GetEODHistoricalData("AAPL", "US", eodParams)
	if err != nil {
		log.Fatalf("Error getting EOD data: %v", err)
	}

	fmt.Printf("Retrieved %d daily quotes\n", len(eodData))
	if len(eodData) > 0 {
		first := eodData[0]
		last := eodData[len(eodData)-1]
		fmt.Printf("First: %s - Open: $%.2f, Close: $%.2f, Volume: %d\n",
			first.Date, first.Open, first.Close, first.Volume)
		fmt.Printf("Last:  %s - Open: $%.2f, Close: $%.2f, Volume: %d\n\n",
			last.Date, last.Open, last.Close, last.Volume)
	}

	fmt.Println("2. Getting Fundamental Data for AAPL...")
	fundamentalData, err := client.GetFundamentalData("AAPL", "US")
	if err != nil {
		log.Fatalf("Error getting fundamental data: %v", err)
	}

	fmt.Printf("Company: %s\n", fundamentalData.General.Name)
	fmt.Printf("Sector: %s\n", fundamentalData.General.Sector)
	fmt.Printf("Industry: %s\n", fundamentalData.General.Industry)
	fmt.Printf("Market Cap: $%.2f billion\n", fundamentalData.Highlights.MarketCapitalization/1e9)
	fmt.Printf("P/E Ratio: %.2f\n", fundamentalData.Highlights.PERatio)
	fmt.Printf("Dividend Yield: %.2f%%\n", fundamentalData.Highlights.DividendYield*100)
	fmt.Printf("EPS: $%.2f\n\n", fundamentalData.Highlights.EarningsShare)

	fmt.Println("Example completed successfully!")
}
