package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type Balance struct {
	Balance int64 `json:"saldo_centavos"`
}

func main() {

	http.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {

		fmt.Fprintln(w, "pong")

	})

	http.HandleFunc("GET /saldo", func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Content-Type", "application/json")

		balance := Balance{
			Balance: 12345,
		}
		if err := json.NewEncoder(w).Encode(&balance); err != nil {
			http.Error(w, "erro", http.StatusInternalServerError)
			return

		}
	})

	fmt.Println("servidor ouvindo em :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
