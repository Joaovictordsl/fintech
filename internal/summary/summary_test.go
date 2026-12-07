package summary

import (
	"fintech/internal/transaction"
	"testing"
)

func TestCalculate(t *testing.T) {

	tests := []struct {
		name    string
		in      []transaction.Transaction
		got     Summary
		wantErr bool
	}{
		{"zero value", []transaction.Transaction{}, Summary{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

		})

	}
}
