package importer

import "io"

type Importer interface {
	Import(r io.Reader) ([]transaction.Transaction, error)
}
