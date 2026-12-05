package importer

import (
	"encoding/csv"
	"fintech/internal/money"
	"fintech/internal/transaction"
	"fmt"
	"io"
	"time"
)

type XP struct{}

func parseDateTime(date, hour string) (time.Time, error) {

	result := date + " " + hour

	layout := "02/01/06 15:04:05"
	t, err := time.Parse(layout, result)
	if err != nil {
		return time.Time{}, fmt.Errorf("data %q inválida: %w", result, err)
	}

	return t, nil
}

func (x XP) Import(r io.Reader) ([]transaction.Transaction, error) {
	reader := csv.NewReader(r)
	reader.Comma = ';'         // a XP separa colunas com ; e não com ,
	reader.FieldsPerRecord = 5 // toda linha tem que ter 5 colunas, senão é erro

	// lê e descarta o cabeçalho
	if _, err := reader.Read(); err != nil {
		return nil, fmt.Errorf("lendo cabeçalho: %w", err)
	}

	var txs []transaction.Transaction
	line := 1 // o cabeçalho foi a linha 1

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		line++
		if err != nil {
			return nil, fmt.Errorf("linha %d: %w", line, err)
		}

		date, err := parseDateTime(record[0], record[1])
		if err != nil {
			return nil, fmt.Errorf("linha %d: %w", line, err)
		}

		amount, err := money.ParseBRL(record[3])
		if err != nil {
			return nil, fmt.Errorf("linha %d: %w", line, err)
		}
		balance, err := money.ParseBRL(record[4])
		if err != nil {
			return nil, fmt.Errorf("linha %d: %w", line, err)
		}

		tx := transaction.Transaction{
			Date:              date,
			Description:       record[2],
			AmountCents:       amount,
			BalanceAfterCents: balance,
		}

		txs = append(txs, tx)

	}

	return txs, nil
}
