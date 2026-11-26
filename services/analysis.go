package services

import (
	"fmt"
	"math"
)

// Analysis représente une analyse affichée sur le dashboard.
type Analysis struct {
	Category string `json:"category"`
	Title    string `json:"title"`
	Message  string `json:"message"`
	Level    string `json:"level"`
}

// GenerateAnalysis réalise les trois analyses du dashboard.
func GenerateAnalysis(cryptos []Crypto, history MarketChart) []Analysis {
	analyses := []Analysis{
		analyzePriceVariation(cryptos),
		analyzeVolume(cryptos),
		analyzeVolatility(history),
	}

	return analyses
}

// Analyse les variations de prix sur 24 heures.
func analyzePriceVariation(cryptos []Crypto) Analysis {
	var rising []string
	var falling []string

	for _, crypto := range cryptos {
		if crypto.PriceChangePercentage >= 5 {
			rising = append(rising, crypto.Name)
		} else if crypto.PriceChangePercentage <= -5 {
			falling = append(falling, crypto.Name)
		}
	}

	if len(rising) > 0 || len(falling) > 0 {
		message := fmt.Sprintf(
			"Fortes variations détectées. Hausses : %v. Baisses : %v.",
			rising,
			falling,
		)

		return Analysis{
			Category: "variation",
			Title:    "Variation des prix",
			Message:  message,
			Level:    "attention",
		}
	}

	return Analysis{
		Category: "variation",
		Title:    "Variation des prix",
		Message:  "Aucune variation supérieure à +5 % ou inférieure à -5 % sur les actifs suivis.",
		Level:    "normal",
	}
}

// Compare les volumes des cryptomonnaies suivies.
func analyzeVolume(cryptos []Crypto) Analysis {
	if len(cryptos) == 0 {
		return Analysis{
			Category: "volume",
			Title:    "Volume des échanges",
			Message:  "Aucune donnée de volume disponible.",
			Level:    "normal",
		}
	}

	var totalVolume float64

	for _, crypto := range cryptos {
		totalVolume += crypto.TotalVolume
	}

	averageVolume := totalVolume / float64(len(cryptos))

	for _, crypto := range cryptos {
		if crypto.TotalVolume > averageVolume*1.5 {
			return Analysis{
				Category: "volume",
				Title:    "Volume des échanges",
				Message: fmt.Sprintf(
					"Le volume de %s est supérieur à 1,5 fois la moyenne des actifs suivis.",
					crypto.Name,
				),
				Level: "attention",
			}
		}
	}

	return Analysis{
		Category: "volume",
		Title:    "Volume des échanges",
		Message:  "Aucun volume ne dépasse 1,5 fois la moyenne des actifs suivis.",
		Level:    "normal",
	}
}

// Mesure la volatilité du Bitcoin à partir de son historique.
func analyzeVolatility(history MarketChart) Analysis {
	if len(history.Prices) < 2 {
		return Analysis{
			Category: "volatility",
			Title:    "Volatilité",
			Message:  "Pas assez de données historiques pour calculer la volatilité.",
			Level:    "normal",
		}
	}

	var returns []float64

	for i := 1; i < len(history.Prices); i++ {
		previousPrice := history.Prices[i-1][1]
		currentPrice := history.Prices[i][1]

		if previousPrice <= 0 {
			continue
		}

		change := ((currentPrice - previousPrice) / previousPrice) * 100
		returns = append(returns, change)
	}

	if len(returns) == 0 {
		return Analysis{
			Category: "volatility",
			Title:    "Volatilité",
			Message:  "Impossible de calculer la volatilité avec les données disponibles.",
			Level:    "normal",
		}
	}

	var average float64

	for _, value := range returns {
		average += value
	}

	average /= float64(len(returns))

	var variance float64

	for _, value := range returns {
		difference := value - average
		variance += difference * difference
	}

	variance /= float64(len(returns))

	volatility := math.Sqrt(variance)

	level := "normal"
	message := fmt.Sprintf(
		"Volatilité mesurée du Bitcoin : %.2f %% par intervalle de données.",
		volatility,
	)

	if volatility >= 1 {
		level = "attention"
		message += " Les fluctuations sont importantes."
	} else {
		message += " Les fluctuations restent limitées."
	}

	return Analysis{
		Category: "volatility",
		Title:    "Volatilité",
		Message:  message,
		Level:    level,
	}
}
