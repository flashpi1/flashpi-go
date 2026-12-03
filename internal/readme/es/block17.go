// Extracted from README.md by internal/cmd/readme: edit the README, then run
// go run ./internal/cmd/readme generate.

package es

import (
	"fmt"
	"github.com/flashpi1/flashpi-go"
	"time"
)

// Block17 is go block 17 of README.md.
func Block17() error {
	document, err := client.Documents.Get(ctx, documentID,
		flashpi.WithTimeout(10*time.Second),
		flashpi.WithLanguage(flashpi.LanguageSpanish),
		flashpi.WithCorrelationID("pedido-42"),
	)
	if err != nil {
		return err
	}
	fmt.Println(document.Status)
	return nil
}
