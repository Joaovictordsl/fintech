package main

import (
	"encoding/json"
	"fintech/internal/money"
	"fintech/internal/summary"
	"fmt"
	"log"
	"net/http"
	"time"
)

// type Balance struct {
// 	Balance int64 `json:"saldo_centavos"`
// }

func fetchSummary(client *http.Client, url string) (*summary.Summary, error) {

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("erro de requisição: %w", err)
	}

	req.Header.Set("User-Agent", "cliente")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erro de resposta: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status invalido: %d", resp.StatusCode)
	}

	var sum summary.Summary
	if err := json.NewDecoder(resp.Body).Decode(&sum); err != nil {
		return nil, fmt.Errorf("erro de decodifição do json: %w", err)
	}

	return &sum, nil

}

func main() {

	client := http.Client{
		Timeout: 5 * time.Second,
	}
	url := "http://localhost:8080/summary"

	sum, err := fetchSummary(&client, url)
	if err != nil {
		log.Fatalf("checando saldo: %v", err)
	}
	fmt.Printf("Quantity: %15d\n", sum.Quantity)
	fmt.Printf("Income:   %15s\n", money.FormatBRL(sum.InCents))
	fmt.Printf("Outcome:  %15s\n", money.FormatBRL(sum.OutCents))
	fmt.Printf("Balance:  %15s\n", money.FormatBRL(sum.Balance))

	// reais := balance.Balance / 100
	// centavos := balance.Balance % 100

	// fmt.Printf("Balance: R$ %d,%02d\n", reais, centavos)

}
