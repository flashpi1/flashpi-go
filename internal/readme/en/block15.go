// Extracted from README.en.md by internal/cmd/readme: edit the README, then run
// go run ./internal/cmd/readme generate.

package en

import (
	"fmt"
	"github.com/flashpi1/flashpi-go"
	"net/http"
	"net/url"
)

// Block15 is go block 15 of README.en.md.
func Block15() error {
	proxy, err := url.Parse("http://proxy.internal:3128")
	if err != nil {
		return err
	}
	client, err := flashpi.NewClient(flashpi.WithHTTPClient(&http.Client{
		Transport: &http.Transport{Proxy: http.ProxyURL(proxy)},
	}))
	if err != nil {
		return err
	}
	fmt.Println(client.Environment())
	return nil
}
