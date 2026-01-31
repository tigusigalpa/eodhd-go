package eodhd

import (
	"fmt"
)

// FundamentalData represents comprehensive fundamental data for a stock, ETF, mutual fund, or index.
type FundamentalData struct {
	General             General             `json:"General"`
	Highlights          Highlights          `json:"Highlights"`
	Valuation           Valuation           `json:"Valuation"`
	SharesStats         SharesStats         `json:"SharesStats"`
	Technicals          Technicals          `json:"Technicals"`
	SplitsDividends     SplitsDividends     `json:"SplitsDividends"`
	AnalystRatings      AnalystRatings      `json:"AnalystRatings"`
	Holders             Holders             `json:"Holders"`
	InsiderTransactions InsiderTransactions `json:"InsiderTransactions"`
	ESGScores           ESGScores           `json:"ESGScores"`
	OutstandingShares   OutstandingShares   `json:"outstandingShares"`
	Earnings            Earnings            `json:"Earnings"`
	Financials          Financials          `json:"Financials"`
}

// General contains general information about the company.
type General struct {
	Code                  string             `json:"Code"`
	Type                  string             `json:"Type"`
	Name                  string             `json:"Name"`
	Exchange              string             `json:"Exchange"`
	CurrencyCode          string             `json:"CurrencyCode"`
	CurrencyName          string             `json:"CurrencyName"`
	CurrencySymbol        string             `json:"CurrencySymbol"`
	CountryName           string             `json:"CountryName"`
	CountryISO            string             `json:"CountryISO"`
	ISIN                  string             `json:"ISIN"`
	CUSIP                 string             `json:"CUSIP"`
	CIK                   string             `json:"CIK"`
	EmployerIdNumber      string             `json:"EmployerIdNumber"`
	FiscalYearEnd         string             `json:"FiscalYearEnd"`
	IPODate               string             `json:"IPODate"`
	InternationalDomestic string             `json:"InternationalDomestic"`
	Sector                string             `json:"Sector"`
	Industry              string             `json:"Industry"`
	GicSector             string             `json:"GicSector"`
	GicGroup              string             `json:"GicGroup"`
	GicIndustry           string             `json:"GicIndustry"`
	GicSubIndustry        string             `json:"GicSubIndustry"`
	Description           string             `json:"Description"`
	Address               string             `json:"Address"`
	AddressData           AddressData        `json:"AddressData"`
	Listings              map[string]Listing `json:"Listings"`
	Officers              map[string]Officer `json:"Officers"`
	Phone                 string             `json:"Phone"`
	WebURL                string             `json:"WebURL"`
	LogoURL               string             `json:"LogoURL"`
	FullTimeEmployees     int                `json:"FullTimeEmployees"`
	UpdatedAt             string             `json:"UpdatedAt"`
}

// AddressData contains structured address information.
type AddressData struct {
	Street  string `json:"Street"`
	City    string `json:"City"`
	State   string `json:"State"`
	Country string `json:"Country"`
	ZIP     string `json:"ZIP"`
}

// Listing represents a stock listing on an exchange.
type Listing struct {
	Code     string `json:"Code"`
	Exchange string `json:"Exchange"`
	Name     string `json:"Name"`
}

// Officer represents a company officer.
type Officer struct {
	Name     string `json:"Name"`
	Title    string `json:"Title"`
	YearBorn string `json:"YearBorn"`
}

// Highlights contains key financial highlights.
type Highlights struct {
	MarketCapitalization       float64 `json:"MarketCapitalization"`
	MarketCapitalizationMln    float64 `json:"MarketCapitalizationMln"`
	EBITDA                     float64 `json:"EBITDA"`
	PERatio                    float64 `json:"PERatio"`
	PEGRatio                   float64 `json:"PEGRatio"`
	WallStreetTargetPrice      float64 `json:"WallStreetTargetPrice"`
	BookValue                  float64 `json:"BookValue"`
	DividendShare              float64 `json:"DividendShare"`
	DividendYield              float64 `json:"DividendYield"`
	EarningsShare              float64 `json:"EarningsShare"`
	EPSEstimateCurrentYear     float64 `json:"EPSEstimateCurrentYear"`
	EPSEstimateNextYear        float64 `json:"EPSEstimateNextYear"`
	EPSEstimateNextQuarter     float64 `json:"EPSEstimateNextQuarter"`
	EPSEstimateCurrentQuarter  float64 `json:"EPSEstimateCurrentQuarter"`
	MostRecentQuarter          string  `json:"MostRecentQuarter"`
	ProfitMargin               float64 `json:"ProfitMargin"`
	OperatingMarginTTM         float64 `json:"OperatingMarginTTM"`
	ReturnOnAssetsTTM          float64 `json:"ReturnOnAssetsTTM"`
	ReturnOnEquityTTM          float64 `json:"ReturnOnEquityTTM"`
	RevenueTTM                 float64 `json:"RevenueTTM"`
	RevenuePerShareTTM         float64 `json:"RevenuePerShareTTM"`
	QuarterlyRevenueGrowthYOY  float64 `json:"QuarterlyRevenueGrowthYOY"`
	GrossProfitTTM             float64 `json:"GrossProfitTTM"`
	DilutedEpsTTM              float64 `json:"DilutedEpsTTM"`
	QuarterlyEarningsGrowthYOY float64 `json:"QuarterlyEarningsGrowthYOY"`
}

// Valuation contains valuation metrics.
type Valuation struct {
	TrailingPE             float64 `json:"TrailingPE"`
	ForwardPE              float64 `json:"ForwardPE"`
	PriceSalesTTM          float64 `json:"PriceSalesTTM"`
	PriceBookMRQ           float64 `json:"PriceBookMRQ"`
	EnterpriseValue        float64 `json:"EnterpriseValue"`
	EnterpriseValueRevenue float64 `json:"EnterpriseValueRevenue"`
	EnterpriseValueEbitda  float64 `json:"EnterpriseValueEbitda"`
}

// SharesStats contains share statistics.
type SharesStats struct {
	SharesOutstanding       int64   `json:"SharesOutstanding"`
	SharesFloat             int64   `json:"SharesFloat"`
	PercentInsiders         float64 `json:"PercentInsiders"`
	PercentInstitutions     float64 `json:"PercentInstitutions"`
	SharesShort             int64   `json:"SharesShort"`
	SharesShortPriorMonth   int64   `json:"SharesShortPriorMonth"`
	ShortRatio              float64 `json:"ShortRatio"`
	ShortPercentOutstanding float64 `json:"ShortPercentOutstanding"`
	ShortPercentFloat       float64 `json:"ShortPercentFloat"`
}

// Technicals contains technical indicators.
type Technicals struct {
	Beta                  float64 `json:"Beta"`
	FiftyTwoWeekHigh      float64 `json:"52WeekHigh"`
	FiftyTwoWeekLow       float64 `json:"52WeekLow"`
	FiftyDayMA            float64 `json:"50DayMA"`
	TwoHundredDayMA       float64 `json:"200DayMA"`
	SharesShort           int64   `json:"SharesShort"`
	SharesShortPriorMonth int64   `json:"SharesShortPriorMonth"`
	ShortRatio            float64 `json:"ShortRatio"`
	ShortPercent          float64 `json:"ShortPercent"`
}

// SplitsDividends contains splits and dividends history.
type SplitsDividends struct {
	ForwardAnnualDividendRate  float64        `json:"ForwardAnnualDividendRate"`
	ForwardAnnualDividendYield float64        `json:"ForwardAnnualDividendYield"`
	PayoutRatio                float64        `json:"PayoutRatio"`
	DividendDate               string         `json:"DividendDate"`
	ExDividendDate             string         `json:"ExDividendDate"`
	LastSplitFactor            string         `json:"LastSplitFactor"`
	LastSplitDate              string         `json:"LastSplitDate"`
	NumberDividendsByYear      map[string]int `json:"NumberDividendsByYear"`
}

// AnalystRatings contains analyst ratings and recommendations.
type AnalystRatings struct {
	Rating      float64 `json:"Rating"`
	TargetPrice float64 `json:"TargetPrice"`
	StrongBuy   int     `json:"StrongBuy"`
	Buy         int     `json:"Buy"`
	Hold        int     `json:"Hold"`
	Sell        int     `json:"Sell"`
	StrongSell  int     `json:"StrongSell"`
}

// Holders contains information about institutional and fund holders.
type Holders struct {
	Institutions map[string]Holder `json:"Institutions"`
	Funds        map[string]Holder `json:"Funds"`
}

// Holder represents a single holder (institution or fund).
type Holder struct {
	Name          string  `json:"name"`
	Date          string  `json:"date"`
	TotalShares   int64   `json:"totalShares"`
	TotalAssets   int64   `json:"totalAssets"`
	CurrentShares int64   `json:"currentShares"`
	Change        int64   `json:"change"`
	ChangePercent float64 `json:"change_p"`
}

// InsiderTransactions contains insider trading information.
type InsiderTransactions struct {
	Transactions []InsiderTransaction `json:"transactions"`
}

// InsiderTransaction represents a single insider transaction.
type InsiderTransaction struct {
	Date            string  `json:"date"`
	OwnerCik        string  `json:"ownerCik"`
	OwnerName       string  `json:"ownerName"`
	IsDirector      bool    `json:"isDirector"`
	IsOfficer       bool    `json:"isOfficer"`
	IsTenPercent    bool    `json:"isTenPercent"`
	OfficerTitle    string  `json:"officerTitle"`
	TransactionDate string  `json:"transactionDate"`
	TransactionCode string  `json:"transactionCode"`
	Amount          int64   `json:"amount"`
	Price           float64 `json:"price"`
	Value           float64 `json:"value"`
	SharesOwned     int64   `json:"sharesOwned"`
}

// ESGScores contains Environmental, Social, and Governance scores.
type ESGScores struct {
	Disclaimer                    string  `json:"Disclaimer"`
	RatingDate                    string  `json:"RatingDate"`
	TotalEsg                      float64 `json:"TotalEsg"`
	TotalEsgPercentile            float64 `json:"TotalEsgPercentile"`
	EnvironmentScore              float64 `json:"EnvironmentScore"`
	EnvironmentScorePercentile    float64 `json:"EnvironmentScorePercentile"`
	SocialScore                   float64 `json:"SocialScore"`
	SocialScorePercentile         float64 `json:"SocialScorePercentile"`
	GovernanceScore               float64 `json:"GovernanceScore"`
	GovernanceScorePercentile     float64 `json:"GovernanceScorePercentile"`
	ControllershipScore           float64 `json:"ControllershipScore"`
	ControllershipScorePercentile float64 `json:"ControllershipScorePercentile"`
}

// OutstandingShares contains historical outstanding shares data.
type OutstandingShares struct {
	Annual    map[string]int64 `json:"annual"`
	Quarterly map[string]int64 `json:"quarterly"`
}

// Earnings contains earnings history and trend data.
type Earnings struct {
	History map[string]EarningsHistory `json:"History"`
	Trend   map[string]EarningsTrend   `json:"Trend"`
	Annual  map[string]EarningsAnnual  `json:"Annual"`
}

// EarningsHistory represents historical earnings data.
type EarningsHistory struct {
	ReportDate        string  `json:"reportDate"`
	Date              string  `json:"date"`
	BeforeAfterMarket string  `json:"beforeAfterMarket"`
	Currency          string  `json:"currency"`
	EpsActual         float64 `json:"epsActual"`
	EpsEstimate       float64 `json:"epsEstimate"`
	EpsDifference     float64 `json:"epsDifference"`
	SurprisePercent   float64 `json:"surprisePercent"`
}

// EarningsTrend represents earnings trend data.
type EarningsTrend struct {
	Date                             string  `json:"date"`
	Period                           string  `json:"period"`
	Growth                           string  `json:"growth"`
	EarningsEstimateAvg              float64 `json:"earningsEstimateAvg"`
	EarningsEstimateLow              float64 `json:"earningsEstimateLow"`
	EarningsEstimateHigh             float64 `json:"earningsEstimateHigh"`
	EarningsEstimateYearAgoEps       float64 `json:"earningsEstimateYearAgoEps"`
	EarningsEstimateNumberOfAnalysts int     `json:"earningsEstimateNumberOfAnalysts"`
	EarningsEstimateGrowth           float64 `json:"earningsEstimateGrowth"`
	RevenueEstimateAvg               float64 `json:"revenueEstimateAvg"`
	RevenueEstimateLow               float64 `json:"revenueEstimateLow"`
	RevenueEstimateHigh              float64 `json:"revenueEstimateHigh"`
	RevenueEstimateYearAgoEps        float64 `json:"revenueEstimateYearAgoEps"`
	RevenueEstimateNumberOfAnalysts  int     `json:"revenueEstimateNumberOfAnalysts"`
	RevenueEstimateGrowth            float64 `json:"revenueEstimateGrowth"`
	EpsTrendCurrent                  float64 `json:"epsTrendCurrent"`
	EpsTrend7daysAgo                 float64 `json:"epsTrend7daysAgo"`
	EpsTrend30daysAgo                float64 `json:"epsTrend30daysAgo"`
	EpsTrend60daysAgo                float64 `json:"epsTrend60daysAgo"`
	EpsTrend90daysAgo                float64 `json:"epsTrend90daysAgo"`
	EpsRevisionsUpLast7days          int     `json:"epsRevisionsUpLast7days"`
	EpsRevisionsUpLast30days         int     `json:"epsRevisionsUpLast30days"`
	EpsRevisionsDownLast7days        int     `json:"epsRevisionsDownLast7days"`
	EpsRevisionsDownLast30days       int     `json:"epsRevisionsDownLast30days"`
}

// EarningsAnnual represents annual earnings data.
type EarningsAnnual struct {
	Date      string  `json:"date"`
	EpsActual float64 `json:"epsActual"`
}

// Financials contains financial statements (balance sheet, income statement, cash flow).
type Financials struct {
	BalanceSheet    FinancialStatements `json:"Balance_Sheet"`
	IncomeStatement FinancialStatements `json:"Income_Statement"`
	CashFlow        FinancialStatements `json:"Cash_Flow"`
}

// FinancialStatements contains quarterly and yearly financial data.
type FinancialStatements struct {
	CurrencySymbol string                            `json:"currency_symbol"`
	Quarterly      map[string]map[string]interface{} `json:"quarterly"`
	Yearly         map[string]map[string]interface{} `json:"yearly"`
}

// GetFundamentalData retrieves comprehensive fundamental data for a stock, ETF, mutual fund, or index.
//
// Parameters:
//   - symbol: The ticker symbol (e.g., "AAPL")
//   - exchange: The exchange code (e.g., "US")
//
// Example:
//
//	data, err := client.GetFundamentalData("AAPL", "US")
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Company: %s\n", data.General.Name)
//	fmt.Printf("Sector: %s\n", data.General.Sector)
//	fmt.Printf("Market Cap: %.2f\n", data.Highlights.MarketCapitalization)
//	fmt.Printf("P/E Ratio: %.2f\n", data.Highlights.PERatio)
//	fmt.Printf("Dividend Yield: %.2f%%\n", data.Highlights.DividendYield * 100)
//
// API Documentation: https://eodhd.com/financial-apis/stock-etfs-fundamental-data-feeds/
func (c *Client) GetFundamentalData(symbol, exchange string) (*FundamentalData, error) {
	if symbol == "" {
		return nil, fmt.Errorf("symbol cannot be empty")
	}
	if exchange == "" {
		return nil, fmt.Errorf("exchange cannot be empty")
	}

	endpoint := fmt.Sprintf("/fundamentals/%s.%s", symbol, exchange)

	body, err := c.get(endpoint, nil)
	if err != nil {
		return nil, err
	}

	var data FundamentalData
	if err := c.unmarshalResponse(body, &data); err != nil {
		return nil, err
	}

	return &data, nil
}
