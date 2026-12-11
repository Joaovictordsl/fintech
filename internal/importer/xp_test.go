package importer

import (
	"testing"
	"time"
)

func TestParseDateTime(t *testing.T) {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatalf("carregando fuso: %v", err)
	}

	tests := []struct {
		name    string
		date    string
		hour    string
		want    time.Time
		wantErr bool
	}{
		{"normal", "02/12/26", "18:37:04", time.Date(2026, 12, 2, 18, 37, 4, 0, loc), false},
		{"meia-noite", "01/01/26", "00:00:00", time.Date(2026, 1, 1, 0, 0, 0, 0, loc), false},
		{"dia inválido", "32/12/26", "10:00:00", time.Time{}, true},
		{"hora inválida", "02/12/26", "25:00:00", time.Time{}, true},
		{"vazio", "", "", time.Time{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseDateTime(tt.date, tt.hour)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseDateTime(%q, %q) erro = %v, esperava erro? %v", tt.date, tt.hour, err, tt.wantErr)
			}
			if !tt.wantErr && !got.Equal(tt.want) {
				t.Errorf("parseDateTime(%q, %q) = %v, quero %v", tt.date, tt.hour, got, tt.want)
			}
		})
	}
}
