// Extracted from README.en.md by internal/cmd/readme: edit the README, then run
// go run ./internal/cmd/readme generate.

package en

import (
	"fmt"
	"github.com/flashpi1/flashpi-go"
)

// Block07 is go block 07 of README.en.md.
func Block07() error {
	switch e := event.(type) {
	case *flashpi.ExportEvent: // e.Data is the export
		switch e.Type {
		case flashpi.ExportEventTypeExportCompleted:
			fmt.Println("Ready to download:", e.Data.ID)
		case flashpi.ExportEventTypeExportFailed:
			fmt.Println("It failed, create another one:", e.Data.ID)
		}
	}
	return nil
}
