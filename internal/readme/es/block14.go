// Extracted from README.md by internal/cmd/readme: edit the README, then run
// go run ./internal/cmd/readme generate.

package es

import (
	"fmt"
)

// Block14 is go block 14 of README.md.
func Block14() error {
	link, err := client.Issuers.CertificateUploadLinks.Create(ctx, issuerID)
	if err != nil {
		return err
	}
	if link.URL != nil {
		fmt.Println(*link.URL) // compártelo: solo viene en esta respuesta
	}
	return nil
}
