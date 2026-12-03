// Extracted from README.md by internal/cmd/readme: edit the README, then run
// go run ./internal/cmd/readme generate.

package es

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

// Block08 is go block 08 of README.md.
func Block08() error {
	link, err := client.Exports.DownloadLink(ctx, export.ID)
	if err != nil {
		return err // 409 export_not_ready hasta que esté completed, 410 export_expired después de 7 días
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, link.URL, nil)
	if err != nil {
		return err
	}
	response, err := http.DefaultClient.Do(request) // fuera del SDK: sin la clave de API
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("descargando la exportación: %s", response.Status)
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
