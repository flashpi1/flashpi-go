// Extracted from README.en.md by internal/cmd/readme: edit the README, then run
// go run ./internal/cmd/readme generate.

package en

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

// Block08 is go block 08 of README.en.md.
func Block08() error {
	link, err := client.Exports.DownloadLink(ctx, export.ID)
	if err != nil {
		return err // 409 export_not_ready until it is completed, 410 export_expired after 7 days
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, link.URL, nil)
	if err != nil {
		return err
	}
	response, err := http.DefaultClient.Do(request) // not through the SDK: without the API key
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("downloading the export: %s", response.Status)
	}
	file, err := os.Create(link.Filename)
	if err != nil {
		return err
	}
	defer file.Close()
	if _, err := io.Copy(file, response.Body); err != nil {
		return err
	}
	return nil
}
