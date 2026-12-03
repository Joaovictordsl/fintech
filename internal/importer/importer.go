package importer

import (
	"fintech/internal/transaction"
	"io"
)

type Importer interface {
	Import(r io.Reader) ([]transaction.Transaction, error)
}
