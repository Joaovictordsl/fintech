package summary

import "fintech/internal/transaction"

type Summary struct {
	Quantity int   `json:"quantity"`
	InCents  int64 `json:"in_cents"`
	OutCents int64 `json:"out_cents"`
	Balance  int64 `json:"balance_cents"`
}

func Calculate(txs []transaction.Transaction) Summary {

	sum := Summary{}

	for _, t := range txs {
		sum.Quantity++
		if t.AmountCents > 0 {
			sum.InCents += t.AmountCents
		} else if t.AmountCents < 0 {
			sum.OutCents += t.AmountCents
		}
	}

	sum.Balance = sum.InCents + sum.OutCents

	return sum
}
