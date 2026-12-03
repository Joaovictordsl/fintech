package money

import (
	"fmt"
	"strconv"
	"strings"
)

func ParseBRL(s string) (int64, error) {

	newStr := strings.TrimSpace(s)

	newStr, foundNegative := strings.CutPrefix(newStr, "-")

	newStr, foundCypher := strings.CutPrefix(newStr, "R$ ")
	if !foundCypher {
		return 0, fmt.Errorf("valor %q sem R$", s)
	}

	newStr = strings.ReplaceAll(newStr, ".", "")
	first, last, foundComma := strings.Cut(newStr, ",")

	if !foundComma {
		return 0, fmt.Errorf("formato inválido. sem vírgula em: %q", s)
	}

	if len(last) != 2 {
		return 0, fmt.Errorf("centavos fora do formato: %q", s)
	}

	newStr = first + last

	num, err := strconv.ParseInt(newStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("convertendo %q: %w", s, err)
	}

	if foundNegative {
		num = -num
	}

	return num, nil

}

func formatBRL(int64) (string, error) {

	return "", nil
}
