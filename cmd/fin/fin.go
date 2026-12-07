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
	fmt.Printf("%-12s%15d\n", "Quantity:", result.Quantity)
	fmt.Printf("%-12s%15s\n", "Income:", money.FormatBRL(result.InCents))
	fmt.Printf("%-12s%15s\n", "Outcome:", money.FormatBRL(result.OutCents))
	fmt.Printf("%-12s%15s\n", "Balance:", money.FormatBRL(result.Balance))
}
