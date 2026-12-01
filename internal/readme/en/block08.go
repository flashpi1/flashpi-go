// Extracted from README.en.md by internal/cmd/readme: edit the README, then run
// go run ./internal/cmd/readme generate.

package en

import (
	"errors"
	"github.com/flashpi1/flashpi-go"
)

// Block08 is go block 08 of README.en.md.
func Block08() error {
	_, err := client.Invoices.Create(ctx, body)
	var flashpiErr *flashpi.Error
	if errors.As(err, &flashpiErr) && flashpiErr.IdempotencyKey != "" {
		saveForRetry(body, flashpiErr.IdempotencyKey) // your retry queue
	}
	return nil
}
