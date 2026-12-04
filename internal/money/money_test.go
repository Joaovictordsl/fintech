package money

import "testing"

func TestParseBRL(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    int64
		wantErr bool
	}{
		{"saldo simples", "R$ 10,00", 1000, false},
		{"com milhar", "R$ 1.020,62", 102062, false},
		{"negativo", "-R$ 36,79", -3679, false},
		{"só centavos", "R$ 0,05", 5, false},
		{"milhões", "R$ 1.234.567,89", 123456789, false},
		{"um centavo negativo", "-R$ 0,01", -1, false},
		{"vazio", "", 0, true},
		{"sem R$", "10,00", 0, true},
		{"texto", "R$ abc", 0, true},
		{"sem centavos", "R$ 10", 0, true},
		{"um dígito nos centavos", "R$ 10,5", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseBRL(tt.in)

			// 1) o erro apareceu (ou não) como esperado?
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseBRL(%q) erro = %v, esperava erro? %v retornou %d", tt.in, err, tt.wantErr, got)

			}
			// 2) se era para dar certo, o valor bate?
			if !tt.wantErr && got != tt.want {
				t.Errorf("ParseBRL(%q) = %d, quero %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestFormatBRL(t *testing.T) {
	tests := []struct {
		name    string
		in      int64
		want    string
		wantErr bool
	}{
		{"saldo simples", 1000, "R$ 10,00", false},
		{"milhao", 150000000, "R$ 1.500.000,00", false},
		{"negativo", -3679, "-R$ 36,79", false},
		{"zero", 0, "R$ 0,00", false},
		{"só centavos", 5, "R$ 0,05", false},
		{"um centavo negativo", -1, "-R$ 0,01", false},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {
			got := FormatBRL(tt.in)
			// if !tt.wantErr {
			// 	t.Fatalf("FormatBRL(%d), esperava erro? %v", tt.in, tt.wantErr)

			// }
			if !tt.wantErr && got != tt.want {
				t.Errorf("FormatBRL(%d) = %q, quero %q", tt.in, got, tt.want)
			}

		})

	}

}
