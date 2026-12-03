// Extracted from README.en.md by internal/cmd/readme: edit the README, then run
// go run ./internal/cmd/readme generate.

package en

import (
	"fmt"
	"github.com/flashpi1/flashpi-go"
)

// Block06 is go block 06 of README.en.md.
func Block06() error {
	export, err := client.Exports.Create(ctx, flashpi.CreateExport{
		IssuerID:      issuerID,
		IssueDateFrom: "2026-11-01",
		IssueDateTo:   "2026-11-30",
	})
	if err != nil {
		return err
	}
	fmt.Println(export.ID, export.Status) // flashpi.ExportStatusQueued
	return nil
}
