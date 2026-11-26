package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type Crypto struct {
	ID                    string  `json:"id"`
	Name                  string  `json:"name"`
	Symbol                string  `json:"symbol"`
	CurrentPrice          float64 `json:"current_price"`
	MarketCap             float64 `json:"market_cap"`
	TotalVolume           float64 `json:"total_volume"`
	PriceChangePercentage float64 `json:"price_change_percentage_24h"`
}

type MarketChart struct {
	Prices [][]float64 `json:"prices"`
}

func GetCryptos() ([]Crypto, error) {
	apiKey := strings.TrimSpace(os.Getenv("COINGECKO_API_KEY"))

	if apiKey == "" {
		return nil, fmt.Errorf("cle API CoinGecko manquante")
	}

	params := url.Values{}
	params.Set("vs_currency", "usd")
	params.Set("ids", "bitcoin,ethereum,solana")
	params.Set("order", "market_cap_desc")
	params.Set("per_page", "10")
	params.Set("page", "1")
	params.Set("price_change_percentage", "24h")

	apiURL := "https://api.coingecko.com/api/v3/coins/markets?" + params.Encode()

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("erreur creation requete : %w", err)
	}

	req.Header.Set("x-cg-demo-api-key", apiKey)
	req.Header.Set("Accept", "application/json")

	client := &http.Client{
		Timeout: 15 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erreur connexion CoinGecko : %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf(
			"erreur CoinGecko HTTP %d : %s",
			resp.StatusCode,
			string(body),
		)
	}

	var cryptos []Crypto

	err = json.NewDecoder(resp.Body).Decode(&cryptos)
	if err != nil {
		return nil, fmt.Errorf("erreur lecture JSON : %w", err)
	}

	return cryptos, nil
}

func GetBitcoinHistory() (*MarketChart, error) {
	apiKey := strings.TrimSpace(os.Getenv("COINGECKO_API_KEY"))

	if apiKey == "" {
		return nil, fmt.Errorf("cle API CoinGecko manquante")
	}

	params := url.Values{}
	params.Set("vs_currency", "usd")
	params.Set("days", "7")

	apiURL := "https://api.coingecko.com/api/v3/coins/bitcoin/market_chart?" + params.Encode()

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("erreur creation requete : %w", err)
	}

	req.Header.Set("x-cg-demo-api-key", apiKey)
	req.Header.Set("Accept", "application/json")

	client := &http.Client{
		Timeout: 15 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erreur connexion CoinGecko : %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf(
			"erreur CoinGecko HTTP %d : %s",
			resp.StatusCode,
			string(body),
		)
	}

	var history MarketChart

	err = json.NewDecoder(resp.Body).Decode(&history)
	if err != nil {
		return nil, fmt.Errorf("erreur lecture historique : %w", err)
	}

	return &history, nil
}
