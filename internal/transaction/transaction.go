package transaction

import (
	"time"
	"uuid"
)

type Transaction struct {
	ID                uuid.UUID `json:"id"`
	Date              time.Time `json:"date"`
	Hour              time.Time `json:"hour"`
	Description       string    `json:"description"`
	Value             int64     `json:"value"`
	Balance           int64     `json:"balance"`
	BalanceAfterCents int64     `json:"balance_after_cents"`
}
