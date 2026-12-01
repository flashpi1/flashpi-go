// Extracted from README.en.md by internal/cmd/readme: edit the README, then run
// go run ./internal/cmd/readme generate.

package en

import (
	"fmt"
	"github.com/flashpi1/flashpi-go"
)

// Block02 is go block 02 of README.en.md.
func Block02() error {
	status, err := client.Status.Get(ctx)
	if err != nil {
		return err
	}
	if sri := status.SRI.Production; sri.Status == flashpi.SRIEnvironmentStatusStatusOutage {
		fmt.Println("The SRI's production services have not answered since", sri.Since)
	}
	return nil
}
