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
	apiKey := os.Getenv("EODHD_API_KEY")
	if apiKey == "" {
		log.Fatal("EODHD_API_KEY environment variable is required")
	}

	client := eodhd.NewClient(apiKey)

	fmt.Println("=== EODHD Go Client - Portfolio Tracker Example ===\n")

	portfolio := []Position{
		{Symbol: "AAPL", Exchange: "US", Shares: 10},
		{Symbol: "MSFT", Exchange: "US", Shares: 15},
		{Symbol: "GOOGL", Exchange: "US", Shares: 5},
		{Symbol: "TSLA", Exchange: "US", Shares: 8},
	}

	fmt.Println("Portfolio Holdings:")
	fmt.Println("-------------------")

	totalValue := 0.0

	for _, position := range portfolio {
		params := eodhd.EODParams{
			Order: "d",
		}

		data, err := client.GetEODHistoricalData(position.Symbol, position.Exchange, params)
		if err != nil {
			log.Printf("Error getting data for %s: %v", position.Symbol, err)
			continue
		}

		if len(data) == 0 {
			log.Printf("No data available for %s", position.Symbol)
			continue
		}

		latestQuote := data[0]
		positionValue := latestQuote.Close * position.Shares
		totalValue += positionValue

		fmt.Printf("%s: %.0f shares @ $%.2f = $%.2f\n",
			position.Symbol, position.Shares, latestQuote.Close, positionValue)

		fundamentalData, err := client.GetFundamentalData(position.Symbol, position.Exchange)
		if err == nil {
			fmt.Printf("  Company: %s\n", fundamentalData.General.Name)
			fmt.Printf("  Sector: %s\n", fundamentalData.General.Sector)
			fmt.Printf("  P/E Ratio: %.2f\n", fundamentalData.Highlights.PERatio)
			fmt.Printf("  Dividend Yield: %.2f%%\n", fundamentalData.Highlights.DividendYield*100)
		}
		fmt.Println()
	}

	fmt.Println("-------------------")
	fmt.Printf("Total Portfolio Value: $%.2f\n", totalValue)

	fmt.Println("\nExample completed successfully!")
}
