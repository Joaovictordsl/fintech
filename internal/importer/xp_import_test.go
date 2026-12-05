package importer

import (
	"strings"
	"testing"
)

func TestXPImport(t *testing.T) {
	csvText := `Data;Hora;Descricao;Valor;Saldo
02/12/26;18:37:04;Pix enviado para Fulano;-R$ 36,79;R$ 1.020,62
03/12/26;09:00:00;Salario;R$ 2.000,00;R$ 3.020,62
`
	txs, err := XP{}.Import(strings.NewReader(csvText))
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(txs) != 2 {
		t.Fatalf("esperava 2 transações, veio %d", len(txs))
	}
	if txs[0].AmountCents != -3679 {
		t.Errorf("valor da 1ª = %d, quero -3679", txs[0].AmountCents)
	}
	if txs[1].BalanceAfterCents != 302062 {
		t.Errorf("saldo da 2ª = %d, quero 302062", txs[1].BalanceAfterCents)
	}
	if txs[0].Description != "Pix enviado para Fulano" {
		t.Errorf("descrição da 1ª = %q", txs[0].Description)
	}
}

func TestXPImportLinhaInvalida(t *testing.T) {
	csvText := `Data;Hora;Descricao;Valor;Saldo
02/12/26;18:37:04;Pix;-R$ 36,79;R$ 1.020,62
02/12/26;18:40:00;Pix;valor-quebrado;R$ 1.000,00
`
	_, err := XP{}.Import(strings.NewReader(csvText))
	if err == nil {
		t.Fatal("esperava erro na linha 3, não veio nenhum")
	}
	if !strings.Contains(err.Error(), "linha 3") {
		t.Errorf("o erro deveria dizer a linha 3, veio: %v", err)
	}
}
