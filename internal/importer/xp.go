package importer

import (
	"fmt"
	"time"
)

// parseDateTime junta "02/12/26" e "18:37:04" num time.Time.
func parseDateTime(date, hour string) (time.Time, error) {
	// 1. junte os dois textos com um espaço no meio
	// 2. monte o layout com a data de referência no formato da XP
	// 3. chame time.Parse e, se der erro, devolva com contexto (%w)

	result := date + " " + hour

	layout := "02/01/06 15:04:05"
	t, err := time.Parse(layout, result)
	if err != nil {
		return time.Time{}, fmt.Errorf("data %q inválida: %w", result, err)
	}

	return t, nil
}
