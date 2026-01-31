package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/tigusigalpa/eodhd-go"
)

func main() {
	apiKey := os.Getenv("EODHD_API_KEY")
	if apiKey == "" {
		log.Fatal("EODHD_API_KEY environment variable is required")
	}

	client := eodhd.NewClient(apiKey)

	fmt.Println("=== EODHD Go Client - Intraday Data Example ===\n")

	now := time.Now()
	yesterday := now.AddDate(0, 0, -1)
	twoDaysAgo := now.AddDate(0, 0, -2)

	fmt.Printf("Getting 5-minute intraday data for AAPL...\n")
	fmt.Printf("Time range: %s to %s\n\n", twoDaysAgo.Format("2006-01-02"), yesterday.Format("2006-01-02"))

	intradayParams := eodhd.IntradayParams{
		Interval: "5m",
		From:     twoDaysAgo.Unix(),
		To:       yesterday.Unix(),
	}

	intradayData, err := client.GetIntradayHistoricalData("AAPL", "US", intradayParams)
	if err != nil {
		log.Fatalf("Error getting intraday data: %v", err)
	}

	fmt.Printf("Retrieved %d intraday quotes\n\n", len(intradayData))

	if len(intradayData) > 0 {
		fmt.Println("First 5 quotes:")
		for i := 0; i < 5 && i < len(intradayData); i++ {
			quote := intradayData[i]
			fmt.Printf("%s - Open: $%.2f, High: $%.2f, Low: $%.2f, Close: $%.2f, Volume: %d\n",
				quote.Datetime, quote.Open, quote.High, quote.Low, quote.Close, quote.Volume)
		}

		if len(intradayData) > 5 {
			fmt.Println("\n...")
			fmt.Println("\nLast 5 quotes:")
			for i := len(intradayData) - 5; i < len(intradayData); i++ {
				quote := intradayData[i]
				fmt.Printf("%s - Open: $%.2f, High: $%.2f, Low: $%.2f, Close: $%.2f, Volume: %d\n",
					quote.Datetime, quote.Open, quote.High, quote.Low, quote.Close, quote.Volume)
			}
		}
	}

	fmt.Println("\nExample completed successfully!")
}
