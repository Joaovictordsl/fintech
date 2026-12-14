package main

import (
	"context"
	"encoding/json"
	"fintech/internal/importer"
	"fintech/internal/storage"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("uso: server <arquivo.csv>")
		os.Exit(1)
	}

	file, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatalf("abrindo arquivo: %v", err)
	}

	txs, err := importer.XP{}.Import(file)
	if err != nil {
		log.Fatalf("erro ao importar arquivo: %v", err)
	}

	defer file.Close()

	store, err := storage.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("erro de conexão: %v", err)
	}

	defer store.Close()

	http.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {

		fmt.Fprintln(w, "pong")

	})

	http.HandleFunc("GET /transactions", func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(&txs); err != nil {
			http.Error(w, "erro", http.StatusInternalServerError)
			return

		}
	})

	http.HandleFunc("GET /summary", func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Content-Type", "application/json")

		sum, err := store.Summary(r.Context())

		if err != nil {
			log.Printf("calculando resumo: %v", err)
			http.Error(w, "erro", http.StatusInternalServerError)
			return

		}
		json.NewEncoder(w).Encode(&sum)

	})

	fmt.Println("servidor ouvindo em :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
