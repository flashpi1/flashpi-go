// Extracted from README.en.md by internal/cmd/readme: edit the README, then run
// go run ./internal/cmd/readme generate.

package en

import (
	"fmt"
)

// Block14 is go block 14 of README.en.md.
func Block14() error {
	certificate, err := client.Issuers.Certificates.Delete(ctx, issuerID, certificateID)
	if err != nil {
		return err
	}
	fmt.Println(certificate.Status, certificate.DeletedAt) // deleted, and when
	return nil
}
