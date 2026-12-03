// Package en compiles the Go examples of README.en.md, which internal/cmd/readme
// writes here.
package en

import (
	"context"

	"github.com/flashpi1/flashpi-go"
)

// What the examples take from the ones before them, or from your own code.
var (
	ctx           = context.Background()
	client        *flashpi.Client
	invoice       = &flashpi.Document{}
	body          flashpi.CreateInvoice
	documentID    string
	issuerID      string
	export        = &flashpi.Export{}
	event         flashpi.WebhookEvent
	certificateID string
	order         struct{ ID string }
	saveForRetry  = func(flashpi.CreateInvoice, string) {}
)
