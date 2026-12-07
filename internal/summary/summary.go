package summary

import "fintech/internal/transaction"

type Summary struct {
	Quantity int
	InCents  int64
	OutCents int64
	Balance  int64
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
