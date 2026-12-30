// Extracted from README.en.md by internal/cmd/readme: edit the README, then run
// go run ./internal/cmd/readme generate.

package en

import (
	"fmt"
)

// Block14 is go block 14 of README.en.md.
func Block14() error {
	link, err := client.Issuers.CertificateUploadLinks.Create(ctx, issuerID)
	if err != nil {
		return err
	}
	if link.URL != nil {
		fmt.Println(*link.URL) // share it: only this response has it
	}
	return nil
}
