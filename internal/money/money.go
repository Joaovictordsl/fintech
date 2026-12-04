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

func FormatBRL(val int64) string {

	var positive int64

	if val < 0 {
		positive = val * -1

	} else {
		positive = val

	}

	unit := positive / 100
	cents := positive % 100

	mil := strconv.FormatInt(unit, 10)
	result := ""
	for i := 0; i < len(mil); i++ {
		faltam := len(mil) - i
		if i != 0 && faltam%3 == 0 {
			result += "."
		}
		result += string(mil[i])
	}

	newStr := fmt.Sprintf("R$ %s,%02d", result, cents)

	if val < 0 {
		return "-" + newStr
	}

	return newStr
}
