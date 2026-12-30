# Flashpi for Go

The official Go SDK for [Flashpi](https://flashpi.com.ec), the electronic invoicing API for
Ecuador's SRI.

[Español](https://github.com/flashpi1/flashpi-go/blob/main/README.md)

- The 54 operations of the API: the six document types, documents (XML, RIDE PDF, email, bulk
  exports), issuers with establishments, emission points and .p12 certificates, webhooks and
  events.
- Structs generated from the API's OpenAPI document, so your editor and the compiler know every
  field.
- A `context.Context` on every call, lists you walk with `range`, and errors you check with
  `errors.As`.
- Safe retries: every issuing request carries an `Idempotency-Key`, so a retry never issues a
  document twice.
- Typed errors (RFC 9457) with their `Code`, field errors and `RequestID`.
- Webhook signature verification (Standard Webhooks) with `net/http` or any framework.
- Go 1.26 or later. No dependencies: the standard library only.

## Install

```bash
go get github.com/flashpi1/flashpi-go
```

## Getting started

Create an API key in the [console](https://flashpi.com.ec/app/) and keep it in the
`FLASHPI_API_KEY` environment variable. An `fp_test_` key issues in the SRI's test environment;
an `fp_live_` key issues real documents in production.

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/flashpi1/flashpi-go"
)

func main() {
	// Reads FLASHPI_API_KEY; you can also pass it: flashpi.NewClient(flashpi.WithAPIKey("fp_test_..."))
	client, err := flashpi.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	invoice, err := client.Invoices.Create(context.Background(), flashpi.CreateInvoice{
		IssuerID:      "<the demo issuer id or yours>",
		Establishment: "001",
		EmissionPoint: "001",
		Customer: flashpi.DocumentParty{
			IDType:  flashpi.IDTypeRUC,
			ID:      new("1760013210001"),
			Name:    new("PRUEBAS SERVICIO DE RENTAS INTERNAS"),
			Address: new("Av. Amazonas y Villalengua, Quito"),
		},
		Items: []flashpi.DocumentItem{{
			Code:        new("P-001"),
			Description: "Test service",
			Quantity:    "1",
			UnitPrice:   "1.00",
			Taxes:       []flashpi.DocumentTax{{Type: flashpi.TaxTypeVAT, Rate: "15"}},
		}},
		Payments: []flashpi.DocumentPayment{{Method: flashpi.PaymentMethodCash, Amount: new("1.15")}},
		Options:  &flashpi.DocumentOptions{WaitForAuthorization: new(true)},
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(invoice.Status, invoice.AccessKey)
}
```

Requests and answers are structs with the API's fields (`invoice.AccessKey` is `accessKey`).
Optional fields are pointers: `new("value")` makes one (the ones that accept `null` are
`flashpi.Nullable`, below). Amounts and quantities are **strings**
(`"1.15"`), never numbers, so no decimals are lost.

With the **demo issuer** you can issue test documents without uploading a certificate: its id is
on the console's Overview (up to 50 documents a day). See
[Sandbox and demo issuer](https://flashpi.com.ec/docs/en/sandbox/).

A client keeps its connections open and is safe to use from several goroutines: create one and
reuse it.

## Issuing documents

| Document                                    | Method                                         |
| ------------------------------------------- | ---------------------------------------------- |
| Invoice (factura)                           | `client.Invoices.Create(ctx, body)`            |
| Credit note (nota de crédito)               | `client.CreditNotes.Create(ctx, body)`         |
| Debit note (nota de débito)                 | `client.DebitNotes.Create(ctx, body)`          |
| Purchase settlement (liquidación de compra) | `client.PurchaseSettlements.Create(ctx, body)` |
| Waybill (guía de remisión)                  | `client.Waybills.Create(ctx, body)`            |
| Withholding (comprobante de retención)      | `client.Withholdings.Create(ctx, body)`        |

They all return the document. By default the answer comes right away with the status
`processing`, and the SRI's outcome arrives by webhook. With
`Options: &flashpi.DocumentOptions{WaitForAuthorization: new(true)}` the API waits for the SRI
(15 s by default, up to 30 s with `WaitTimeoutSeconds`) and returns `authorized`, `rejected` or
`failed`; if the SRI takes longer, it returns `processing` or `pending_sri` and the document
carries on.

In invoices, debit notes, purchase settlements and the supporting documents of a withholding,
the last payment may leave out `Amount`: Flashpi gives it what the other payments leave of the
total (all of it when it is the only one). With several payments none can be zero
(`zero_payment`).

`client.Status.Get(ctx)` tells whether the API answers and, in `SRI`, how the SRI's web services
are doing in test (`Test`) and production (`Production`), which Flashpi checks every minute:
`operational`, `degraded` (the slower one answered in 3 seconds or more), `outage` (two checks in
a row failed; Flashpi keeps the documents and retries them) or `unknown` (no recent check).
`Since` says since when, `CheckedAt` when the latest check finished and `LatencyMs` how long it
took.

```go
status, err := client.Status.Get(ctx)
if err != nil {
	return err
}
if sri := status.SRI.Production; sri.Status == flashpi.SRIEnvironmentStatusStatusOutage {
	fmt.Println("The SRI's production services have not answered since", sri.Since)
}
```

## Documents

```go
document, err := client.Documents.Get(ctx, invoice.ID)
if err != nil {
	return err
}
fmt.Println(document.Status)

xml, err := client.Documents.XML(ctx, invoice.ID)
if err != nil {
	return err
}
fmt.Println(xml.Kind) // flashpi.DocumentXMLKindAuthorized once the SRI authorized it

pdf, err := client.Documents.PDF(ctx, invoice.ID) // the RIDE, as bytes
if err != nil {
	return err
}
if err := os.WriteFile(invoice.AccessKey+".pdf", pdf, 0o644); err != nil {
	return err
}

// Emails the RIDE and the XML to the buyer again.
if _, err := client.Documents.SendEmail(ctx, invoice.ID, nil); err != nil {
	return err
}
```

## Lists and pagination

`List` walks every page with `range`, fetching them as you go. When a page fails, you get the
error in `err`:

```go
params := &flashpi.DocumentListParams{
	Status:        new(flashpi.DocumentStatusAuthorized),
	IssueDateFrom: new("2026-11-01"),
}
for document, err := range client.Documents.List(ctx, params) {
	if err != nil {
		return err
	}
	fmt.Println(document.AccessKey)
}
```

`ListPage` returns one page at a time, and `NextPage` the next one (`nil` after the last):

```go
page, err := client.Documents.ListPage(ctx, &flashpi.DocumentListParams{Limit: new(50)})
for page != nil && err == nil {
	fmt.Println(len(page.Data)) // the documents of this page
	page, err = page.NextPage(ctx)
}
if err != nil {
	return err
}
```

Filters use the API's names (`IssueDateFrom`, `IssuerID`), and `nil` means no filters. `Limit`
is the size of each page: `List` walks every page, so `break` out of the loop once you have what
you need.

## Exports

An export puts in one ZIP the authorized XML and the RIDE (PDF) of every authorized document of
an issuer issued between two dates (at most one year, calendar dates in Ecuador), plus an
`index.csv` with one row per document of those dates in any status. It exports the documents of
your key's mode (test or live) and uses no credits.

```go
export, err := client.Exports.Create(ctx, flashpi.CreateExport{
	IssuerID:      issuerID,
	IssueDateFrom: "2026-11-01",
	IssueDateTo:   "2026-11-30",
})
if err != nil {
	return err
}
fmt.Println(export.ID, export.Status) // flashpi.ExportStatusQueued
```

Flashpi builds it in the background (`queued`, then `processing`, with `ProcessedCount` as its
progress). The `export.completed` and `export.failed` webhooks tell you when it is done (a
`*flashpi.ExportEvent` whose `Data` is the export), or read it with
`client.Exports.Get(ctx, export.ID)`; the SDK has no method that waits for it. An issuer has one
export of each mode at a time: while one is queued or being built, `Create` answers 409
`export_in_progress`. `client.Exports.List(ctx, &flashpi.ExportListParams{IssuerID: new(issuerID)})`
walks the exports of your key's mode, newest first.

```go
switch e := event.(type) {
case *flashpi.ExportEvent: // e.Data is the export
	switch e.Type {
	case flashpi.ExportEventTypeExportCompleted:
		fmt.Println("Ready to download:", e.Data.ID)
	case flashpi.ExportEventTypeExportFailed:
		fmt.Println("It failed, create another one:", e.Data.ID)
	}
}
```

Once it is `completed`, `DownloadLink` gives a link to its ZIP, straight from storage, for 7 days.
Each link works for **5 minutes** (a download that started finishes): ask for a new one whenever
you need it. Fetch it with a plain HTTP request, **without** the `Authorization` header: the link
carries its own signature, the storage refuses a request that also brings another kind of
authentication, and your API key must never go anywhere but Flashpi.

```go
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
```

## Errors

Every error of the API is a `*flashpi.APIError`, wrapped in a type of its own when its HTTP status
has one (the ones in the table; others, such as 405 or 413, come as a `*flashpi.APIError`). Check it
with `errors.As` and branch on `Code`, which is stable and in English; `Message` follows the
requested language.

```go
_, err := client.Invoices.Create(ctx, body)

var invalid *flashpi.UnprocessableEntityError
var apiErr *flashpi.APIError
switch {
case errors.As(err, &invalid):
	fmt.Println(invalid.Code) // "validation_failed", "total_mismatch", ...
	for _, field := range invalid.Errors {
		fmt.Println(field.Field, field.Message)
	}
case errors.As(err, &apiErr):
	fmt.Println(apiErr.Status, apiErr.Code, apiErr.RequestID) // share RequestID with support
case err != nil:
	return err // no answer from the API: *flashpi.ConnectionError, *flashpi.TimeoutError, ...
}
```

| Type                       | Status | Examples of `Code`                                                                             |
| -------------------------- | ------ | ---------------------------------------------------------------------------------------------- |
| `BadRequestError`          | 400    | `malformed_json`, `invalid_idempotency_key`                                                    |
| `AuthenticationError`      | 401    | `authentication_required`, `invalid_api_key`                                                   |
| `APIError`                 | 402    | `insufficient_credits`                                                                         |
| `PermissionDeniedError`    | 403    | `key_read_only`, `key_scope_mismatch`, `ip_not_allowed`, `live_key_required`, `credits_frozen` |
| `NotFoundError`            | 404    | `not_found`                                                                                    |
| `ConflictError`            | 409    | `sequential_already_used`, `certificate_required`, `ride_not_available`                        |
| `APIError`                 | 410    | `export_expired`                                                                               |
| `UnprocessableEntityError` | 422    | `validation_failed`, `total_mismatch`                                                          |
| `RateLimitError`           | 429    | `demo_issuer_quota_exceeded`, `account_email_limit_reached`                                    |
| `InternalServerError`      | 5xx    | `internal_error`                                                                               |
| `ConnectionError`          | —      | no answer (network); `TimeoutError` when time ran out                                          |

Every one of them can also be read as a `*flashpi.Error` with `errors.As`. Some errors carry
extra data in `apiErr.Problem`, such as `DocumentID`, `Limit`, `ResetsAt` or `RIDEStatus`. For
messages in Spanish: `flashpi.NewClient(flashpi.WithLanguage(flashpi.LanguageSpanish))`.

When issuing, a 409 `certificate_required`, `certificate_expired`, `certificate_not_yet_valid`,
`certificate_blocked` or `certificate_revoked` means the issuer has no certificate that can sign in
the mode of the key (none accepted, or the reason of the newest one): nothing is created and no
sequential is used, so issue again once one can sign. It is not retried.

A 422 `validation_failed` also lists in `Errors` the SRI rules the API checks at issue, for
example `final_consumer_limit_exceeded` (an invoice to a final consumer above USD 50.00, VAT
included) and, on a credit note for an invoice you issued with Flashpi,
`modified_document_not_authorized`, `date_mismatch`, `final_consumer_invoice` and
`credit_exceeds_invoice`. The message gives the limit, the date, the status or the amount still
available.

## Retries and idempotency

The SDK retries network errors, timeouts, and 408, 429 and 5xx answers up to 2 times, with
growing waits, except a 501, a 503 `demo_issuer_unavailable` and answers that ask to wait
(`Retry-After`) more than 60 s; it also retries a 409 `idempotency_key_in_progress`. Every POST
carries an `Idempotency-Key` that its retries repeat, so the API never issues twice:

- When a retry finds that the first attempt did create the document, the SDK returns that
  document.
- When the first attempt is still running on the API (for example, the connection dropped while
  it waited for the SRI), the SDK waits for it with the same key, up to the call's time limit,
  without using up retries.

To use your own key (for example your order id), pass it to the call:

```go
_, err := client.Invoices.Create(ctx, body, flashpi.WithIdempotencyKey("order-"+order.ID))
if err != nil {
	return err
}
```

If issuing still fails, the error carries the key it used in `IdempotencyKey`. Trying again with
`flashpi.WithIdempotencyKey(key)` never issues a second document: within 24 hours the API
returns the first answer again; after that (or if the API lost track of the first attempt), the
call fails with a 422 `idempotency_key_reused` whose `Problem.DocumentID` is the existing
document (read it with `client.Documents.Get`).

```go
_, err := client.Invoices.Create(ctx, body)
var flashpiErr *flashpi.Error
if errors.As(err, &flashpiErr) && flashpiErr.IdempotencyKey != "" {
	saveForRetry(body, flashpiErr.IdempotencyKey) // your retry queue
}
```

The `ctx` bounds the whole call, retries included. When it is cancelled or its deadline passes,
the call stops without retrying and returns a `*flashpi.Error` with its key, for which
`errors.Is(err, context.Canceled)` (or `context.DeadlineExceeded`) is true. An attempt that runs
out of its own time (`flashpi.WithTimeout`) matches `context.DeadlineExceeded` too, as in
`net/http`: check `*flashpi.TimeoutError` or `ctx.Err()` first to tell them apart.

Daily limits (such as the demo issuer's quota) are not retried: they come as a
`*flashpi.RateLimitError`, whose `RetryAfter()` says how long to wait.

A 402 `insufficient_credits` (the account has no credits left for a live document; test
documents stay free) and a 403 `credits_frozen` (the account's credits are on hold while Flashpi
reviews a payment; contact soporte@flashpi.com.ec) are not retried either.

## Webhooks

Verify every webhook with the body **exactly as received** (not parsed) and the endpoint's
`whsec_` secret. `flashpi.UnwrapWebhook` needs no API key and does no I/O, and returns the event:
use a type switch.

```go
package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/flashpi1/flashpi-go"
)

func main() {
	http.HandleFunc("POST /webhooks/flashpi", flashpiWebhook)
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func flashpiWebhook(w http.ResponseWriter, r *http.Request) {
	// The body arrives before the signature is checked: limit its size.
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 10<<20))
	if err != nil {
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		return
	}
	event, err := flashpi.UnwrapWebhook(body, r.Header, os.Getenv("FLASHPI_WEBHOOK_SECRET"))
	var invalid *flashpi.WebhookVerificationError
	switch {
	case errors.As(err, &invalid) && invalid.Reason == flashpi.WebhookInvalidSecret:
		// An empty or mistyped secret is your configuration, not a forged webhook.
		log.Println(err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	case errors.As(err, &invalid):
		w.WriteHeader(http.StatusBadRequest)
		return
	case err != nil:
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	switch e := event.(type) {
	case *flashpi.WebhookEndpointVerificationEvent:
		// The endpoint's activation: answer the challenge.
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"challenge": e.Data.Challenge})
		return
	case *flashpi.DocumentEvent: // e.Data is the document
		switch e.Type {
		case flashpi.DocumentEventTypeInvoiceAuthorized:
			log.Println("Authorized", e.Data.AccessKey)
		case flashpi.DocumentEventTypeInvoiceRejected:
			log.Println("Rejected", e.Data.SRIMessages)
		}
	}
	w.WriteHeader(http.StatusNoContent)
}
```

With Gin, Echo, chi or Fiber, pass the raw body and the request's headers the same way. Answer 400
to a webhook that fails verification, except `WebhookInvalidSecret`: that is your secret, not the
webhook, so log it and answer 500 (Flashpi will retry).

Store `event.Info().ID` and skip repeats: an event can arrive more than once. During a secret
rotation Flashpi signs with both the new and the previous secret, so either works. If the
endpoint uses `thin` mode (no `data`), the event is a `*flashpi.ThinEvent`: fetch the whole event
with `client.Events.Get(ctx, e.ID)`. An event type this version does not know comes as a
`*flashpi.UnknownEvent`.

## Issuers and certificates

These operations need an account-wide key with read and write access.

An issuer starts from its electronic signature (.p12): Flashpi checks it, reads the RUC and asks
the SRI, and gives you a `Prefill` with what it found so you can build the issuer.

```go
p12, err := os.ReadFile("firma.p12")
if err != nil {
	return err
}
onboarding, err := client.IssuerOnboardings.Create(ctx, flashpi.CertificateUpload{
	File:     bytes.NewReader(p12),
	Password: os.Getenv("P12_PASSWORD"),
})
for err == nil && onboarding.Status == flashpi.IssuerOnboardingStatusVerifying {
	time.Sleep(2 * time.Second)
	onboarding, err = client.IssuerOnboardings.Get(ctx, onboarding.ID)
}
if err != nil {
	return err
}
if onboarding.Status != flashpi.IssuerOnboardingStatusReady {
	return fmt.Errorf("the signature cannot be used: %v", onboarding.Rejection)
}

var completed *flashpi.CompletedIssuerOnboarding
if onboarding.ExistingIssuer != nil {
	// You already have that RUC: the certificate is added to that issuer (a renewal).
	completed, err = client.IssuerOnboardings.Complete(ctx, onboarding.ID, nil)
} else {
	// A new RUC: you confirm the issuer's data, starting from the prefill.
	issuer := flashpi.CompleteIssuerOnboarding{
		LegalName:         new("MY COMPANY S.A."),
		HeadOfficeAddress: new("Av. Amazonas N24-100, Quito"),
		TaxProfile:        &flashpi.IssuerTaxProfileInput{KeepsAccounting: false},
		// When onboarding.RUCNeedsConfirmation is true, send RUC too.
	}
	if prefill := onboarding.Prefill; prefill != nil {
		issuer.LegalName = cmp.Or(prefill.LegalName, issuer.LegalName)
		issuer.HeadOfficeAddress = cmp.Or(prefill.HeadOfficeAddress, issuer.HeadOfficeAddress)
		issuer.TaxProfile.KeepsAccounting = prefill.TaxProfile.KeepsAccounting != nil && *prefill.TaxProfile.KeepsAccounting
		if regime := prefill.TaxProfile.RIMPERegime; regime != nil && *regime != flashpi.IssuerOnboardingPrefillTaxProfileRIMPERegimeGeneral {
			issuer.TaxProfile.RIMPERegime = flashpi.NullableOf(flashpi.RIMPERegime(*regime))
		}
		// For a special taxpayer or a withholding agent, add their resolution numbers.
	}
	completed, err = client.IssuerOnboardings.Complete(ctx, onboarding.ID, &issuer)
}
if err != nil {
	return err
}

for establishment, err := range client.Issuers.Establishments.List(ctx, completed.Issuer.ID, nil) {
	if err != nil {
		return err
	}
	fmt.Println(establishment.Code)
}
```

The `File` is an `io.Reader` (the bytes of the .p12 with `bytes.NewReader`, or an open
`*os.File`) of up to 1 MiB. The SDK reads it once, before sending anything, and does not close
it.

To **renew an issuer's signature** for test and live mode at once, run the same flow with the
new .p12: Flashpi recognizes the RUC (`ExistingIssuer`) and `Complete` with no data adds the
certificate. When the issuer already has live documents, use a live key (`fp_live_`): with a test
key the API answers 403 `live_key_required`, as it does when you change the issuer, its
establishments or its emission points.
`client.Issuers.Certificates.Upload(ctx, issuerID, flashpi.CertificateUpload{...})`, instead,
uploads a certificate for the mode of the key you use only (test or live).

To **ask the holder for the signature** (a worker, a customer) without the .p12 or its password
going through your servers, create a link for the issuer and share it:

```go
link, err := client.Issuers.CertificateUploadLinks.Create(ctx, issuerID)
if err != nil {
	return err
}
if link.URL != nil {
	fmt.Println(*link.URL) // share it: only this response has it
}
```

That person uploads the signature on a Flashpi page, with no user, and accepts an authorization you
can read later in `Authorization`. The link works 7 days and for one signature of that issuer's
RUC, in the mode of your key, and creating another one revokes it. Flashpi does not keep `URL`: it
is `nil` in `Get` and `List`, and also when the response was lost and the SDK retried. In that
case, create another link. `Get` tells you its `Status`, and `Revoke` revokes it. When the
signature is accepted you receive `certificate.verified` or `certificate.pending`.

Flashpi tells you before a **signature expires**: the `certificate.expiring` event comes 30 and 7
days before, and `certificate.expired` when it expires. `Data.ValidUntil` is the date. There is no
notice when the issuer already has another signature that lasts longer.

An accepted certificate may carry `Warnings`: `ruc_mismatch`
(`flashpi.CertificateWarningCodeRUCMismatch`) marks a test certificate that is not for the
issuer's RUC, which signs test documents only and does not count for live API keys.

To **delete a certificate** (one that leaked, or one you no longer use), call `Delete`: Flashpi
erases its .p12 and its password at once and returns it with the status `deleted`
(`flashpi.CertificateStatusDeleted`) and `DeletedAt`. It never signs again: until another
certificate is accepted, issuing answers 409 `certificate_required` without creating the document,
and documents created before that and not signed yet fail with that code. Its public data (subject,
serial number, fingerprint, validity) stays, so the documents it signed remain explainable, and
Flashpi sends the `certificate.deleted` event.

```go
certificate, err := client.Issuers.Certificates.Delete(ctx, issuerID, certificateID)
if err != nil {
	return err
}
fmt.Println(certificate.Status, certificate.DeletedAt) // deleted, and when
```

While documents are being signed with it, or while it is still `processing`, the API answers 409
`certificate_in_use`: try again in a few minutes. A certificate of both modes (`AllModes`, from an
issuer onboarding) whose issuer has live documents needs a live key (403 `live_key_required`).
A 503 `service_unavailable` means the certificate is deleted but its .p12 still has to be erased:
the SDK retries it, and calling `Delete` again finishes it (deleting a deleted certificate changes
nothing).

When it is `ready`, `onboarding.Certificate.Holder` says whose signature it is: show its
`CompanyName` as the company (the razón social; `nil` for a natural person) and `JobTitle` as the
holder's job title (cargo). `Organization` is the certificate's O as it comes, and some
certification authorities put their own name there.

## Optional fields and null

Optional fields are pointers (`nil` is not sent) and `new(value)` makes them. The fields a request
may send as `null` are `flashpi.Nullable`: `flashpi.Null` sends `null` (in an update, it clears the
field), `flashpi.NullableOf` sends a value, and an unset one is not sent. They are in updates and
in some creates too, such as the tax profile's `RIMPERegime` or a webhook endpoint's
`Description`.

```go
_, err := client.Issuers.Update(ctx, issuerID, flashpi.UpdateIssuer{
	TradeName:          flashpi.Null[string](), // clears the trade name
	SendEmailByDefault: new(false),
	Branding:           &flashpi.IssuerBrandingInput{BrandColor: flashpi.NullableOf("#0C160D")},
})
if err != nil {
	return err
}
```

## Options

```go
client, err := flashpi.NewClient(
	flashpi.WithAPIKey(os.Getenv("FLASHPI_API_KEY")), // defaults to the FLASHPI_API_KEY variable
	flashpi.WithLanguage(flashpi.LanguageSpanish),    // language of the messages: English (default) or Spanish
	flashpi.WithTimeout(60*time.Second),              // per attempt (at least the SRI wait + 15 s with waitForAuthorization)
	flashpi.WithMaxRetries(2),                        // 0 turns retries off
)
if err != nil {
	return err
}
fmt.Println(client) // shows the environment and the URL, never the key
```

Every method also takes, last, the options of that call: `flashpi.WithIdempotencyKey`,
`flashpi.WithTimeout`, `flashpi.WithMaxRetries`, `flashpi.WithLanguage`,
`flashpi.WithCorrelationID` (your own id, which Flashpi logs) and `flashpi.WithHeader`.

```go
document, err := client.Documents.Get(ctx, documentID,
	flashpi.WithTimeout(10*time.Second),
	flashpi.WithLanguage(flashpi.LanguageSpanish),
	flashpi.WithCorrelationID("order-42"),
)
if err != nil {
	return err
}
fmt.Println(document.Status)
```

To see the HTTP response and the request id, pass `flashpi.WithResponseInto`:

```go
var response flashpi.Response
document, err := client.Documents.Get(ctx, documentID, flashpi.WithResponseInto(&response))
if err != nil {
	return err
}
fmt.Println(document.Status, response.StatusCode, response.RequestID)
```

To send the requests through your own `*http.Client` (a proxy, a test transport), pass it with
`flashpi.WithHTTPClient`. The SDK never follows redirects.

```go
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
```

In tests, an `httptest.Server` (with `flashpi.WithBaseURL`) or a `http.RoundTripper` of your own
answers in place of the API.

## Servers only

Your API key is a secret: use the SDK on your servers, never in code that runs on your users'
devices. `fmt.Println(client)` shows the environment and the URL, never the key.

## License

[MIT](https://github.com/flashpi1/flashpi-go/blob/main/LICENSE) © 2026 SIGNIADIGITAL S.A.
