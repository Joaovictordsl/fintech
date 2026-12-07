package main

import (
	"fintech/internal/importer"
	"fintech/internal/money"
	"fintech/internal/summary"
	"fmt"
	"log"
	"os"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("uso: fin <arquivo.csv>")
		os.Exit(1)
	}

	file, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatalf("abrindo arquivo: %v", err)
	}

	defer file.Close()

	txs, err := importer.XP{}.Import(file)
	if err != nil {
		log.Fatalf("erro ao importar arquivo: %v", err)
	}

	result := summary.Calculate(txs)
	fmt.Printf("Income: %s\nOutcome: %s\nBalance: %s\n", money.FormatBRL(result.InCents), money.FormatBRL(result.OutCents), money.FormatBRL(result.Balance))

}
