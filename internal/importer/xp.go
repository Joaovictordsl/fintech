package importer

import (
	"encoding/csv"
	"fintech/internal/money"
	"fintech/internal/transaction"
	"fmt"
	"io"
	"strings"
	"time"
)

type XP struct{}

func parseDateTime(date, hour string) (time.Time, error) {

	result := date + " " + hour
	layout := "02/01/06 15:04:05"
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return time.Time{}, fmt.Errorf("erro ao carregar local: %w", err)
	}
	t, err := time.ParseInLocation(layout, result, loc)
	if err != nil {
		return time.Time{}, fmt.Errorf("data %q inválida: %w", result, err)
	}

	return t, nil
}

func (x XP) Import(r io.Reader) ([]transaction.Transaction, error) {
	reader := csv.NewReader(r)
	reader.Comma = ';'
	reader.FieldsPerRecord = 5

	// lê e descarta o cabeçalho
	if _, err := reader.Read(); err != nil {
		return nil, fmt.Errorf("lendo cabeçalho: %w", err)
	}

	var txs []transaction.Transaction
	line := 1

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

		description := strings.ReplaceAll(record[2], "\x00", "")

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
			Description:       description,
			AmountCents:       amount,
			BalanceAfterCents: balance,
		}

		txs = append(txs, tx)

	}

	return txs, nil
}
