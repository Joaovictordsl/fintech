package main

import (
	"context"
	"fintech/internal/importer"
	"fintech/internal/storage"
	"fmt"
	"log"
	"os"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("uso: import <arquivo.csv>")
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

	fmt.Println(len(txs), "transações lidas")

	store, err := storage.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("banco: %v", err)
	}

	defer store.Close()
	fmt.Println(store.SaveTransactions(context.Background(), txs))

}
