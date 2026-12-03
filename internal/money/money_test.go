package money

import "testing"

func TestDobro(t *testing.T) {
	tests := []struct {
		name string
		in   int
		want int
	}{
		{"positivo", 2, 4},
		{"zero", 0, 0},
		{"negativo", -3, -6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Dobro(tt.in); got != tt.want {
				t.Errorf("Dobro(%d) = %d, quero %d", tt.in, got, tt.want)
			}
		})
	}
}
