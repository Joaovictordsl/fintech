package summary

import (
	"testing"

	"fintech/internal/transaction"
)

func TestCalculate(t *testing.T) {
	tests := []struct {
		name string
		in   []transaction.Transaction
		want Summary
	}{
		{
			name: "lista vazia",
			in:   []transaction.Transaction{},
			want: Summary{},
		},
		{
			name: "só entradas",
			in: []transaction.Transaction{
				{AmountCents: 1000},
				{AmountCents: 500},
			},
			want: Summary{Quantity: 2, InCents: 1500, OutCents: 0, Balance: 1500},
		},
		{
			name: "só saídas",
			in: []transaction.Transaction{
				{AmountCents: -3679},
				{AmountCents: -1},
			},
			want: Summary{Quantity: 2, InCents: 0, OutCents: -3680, Balance: -3680},
		},
		{
			name: "mistura",
			in: []transaction.Transaction{
				{AmountCents: 200000},
				{AmountCents: -3679},
				{AmountCents: -50000},
			},
			want: Summary{Quantity: 3, InCents: 200000, OutCents: -53679, Balance: 146321},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Calculate(tt.in)
			if got != tt.want {
				t.Errorf("Calculate() = %+v, quero %+v", got, tt.want)
			}
		})
	}
}
