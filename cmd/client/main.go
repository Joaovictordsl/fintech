package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type Balance struct {
	Balance int64 `json:"saldo_centavos"`
}

func checkBalance(client *http.Client, url string) (*Balance, error) {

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

	var balance Balance
	if err := json.NewDecoder(resp.Body).Decode(&balance); err != nil {
		return nil, fmt.Errorf("erro de decodifição do json: %w", err)
	}

	return &balance, nil

}

func main() {

	client := http.Client{
		Timeout: 5 * time.Second,
	}
	url := "http://localhost:8080/saldo"

	balance, err := checkBalance(&client, url)
	if err != nil {
		log.Fatalf("checando saldo: %v", err)
	}

	reais := balance.Balance / 100
	centavos := balance.Balance % 100

	fmt.Printf("Balance: R$ %d,%02d\n", reais, centavos)

}
