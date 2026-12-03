// Extracted from README.md by internal/cmd/readme: edit the README, then run
// go run ./internal/cmd/readme generate.

package es

import (
	"fmt"
	"github.com/flashpi1/flashpi-go"
)

// Block07 is go block 07 of README.md.
func Block07() error {
	switch e := event.(type) {
	case *flashpi.ExportEvent: // e.Data es la exportación
		switch e.Type {
		case flashpi.ExportEventTypeExportCompleted:
			fmt.Println("Lista para descargar:", e.Data.ID)
		case flashpi.ExportEventTypeExportFailed:
			fmt.Println("Falló, crea otra:", e.Data.ID)
		}
	}
	return nil
}
