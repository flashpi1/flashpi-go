package flashpi

import (
	"context"
	"encoding/json"
	"net/url"
	"testing"
	"time"
)

func TestNullable(t *testing.T) {
	cases := []struct {
		body UpdateIssuer
		want string
	}{
		{UpdateIssuer{}, `{}`},
		{UpdateIssuer{TradeName: Null[string]()}, `{"tradeName":null}`},
		{UpdateIssuer{TradeName: NullableOf("")}, `{"tradeName":""}`},
		{UpdateIssuer{TradeName: NullableOf("La Pradera"), LegalName: ptr("X")}, `{"legalName":"X","tradeName":"La Pradera"}`},
		{
			UpdateIssuer{TaxProfile: &IssuerTaxProfilePatch{RIMPERegime: Null[RIMPERegime](), KeepsAccounting: ptr(false)}},
			`{"taxProfile":{"keepsAccounting":false,"rimpeRegime":null}}`,
		},
		{
			UpdateIssuer{TaxProfile: &IssuerTaxProfilePatch{RIMPERegime: NullableOf(RIMPERegimeEntrepreneur)}},
			`{"taxProfile":{"rimpeRegime":"entrepreneur"}}`,
		},
	}
	for _, tc := range cases {
		data, err := json.Marshal(tc.body)
		if err != nil || string(data) != tc.want {
			t.Errorf("got %s %v, want %s", data, err, tc.want)
		}
	}
	content, _ := encodeJSON(CreateWebhookEndpoint{URL: "https://a.test/?x=1&y=<2>", Description: NullableOf("A & B <c>")})
	if string(content) != `{"url":"https://a.test/?x=1&y=<2>","description":"A & B <c>","enabledEvents":null}` {
		t.Errorf("body = %s", content)
	}
	var zero Nullable[int]
	if !zero.IsZero() || zero.IsNull() {
		t.Error("the zero value is not unset")
	}
	if value, ok := NullableOf(3).Value(); !ok || value != 3 {
		t.Error("NullableOf lost its value")
	}
	if _, ok := Null[int]().Value(); ok || !Null[int]().IsNull() {
		t.Error("Null has a value")
	}
	if data, _ := json.Marshal([]Nullable[int]{zero, NullableOf(1)}); string(data) != "[null,1]" {
		t.Errorf("outside omitzero: %s", data)
	}
	var read struct {
		A Nullable[string] `json:"a"`
		B Nullable[string] `json:"b"`
		C Nullable[string] `json:"c"`
	}
	if err := json.Unmarshal([]byte(`{"a":null,"b":"x"}`), &read); err != nil {
		t.Fatal(err)
	}
	if !read.A.IsNull() || !read.C.IsZero() {
		t.Errorf("got %+v", read)
	}
	if value, ok := read.B.Value(); !ok || value != "x" {
		t.Errorf("B = %q", value)
	}
	if err := json.Unmarshal([]byte(`{"a":1}`), &read); err == nil {
		t.Error("a number was read as a string")
	}
}

func TestAnIncomeTaxWithholdingMayLeaveItsRateOut(t *testing.T) {
	// A code with one percentage in the Catálogo ATS takes it when the request leaves rate out.
	line := Withholding{Tax: WithholdingTaxIncomeTax, Code: "312", TaxableBase: "1000.00"}
	data, err := json.Marshal(line)
	if err != nil || string(data) != `{"tax":"income_tax","code":"312","taxableBase":"1000.00"}` {
		t.Errorf("got %s %v", data, err)
	}
}

func TestADocumentFromTheAPI(t *testing.T) {
	body := `{"id":"d1","type":"invoice","environment":"test","status":"pending_sri","accessKey":"k",
		"createdAt":"2026-11-13T12:00:00.123Z","counterparty":null,"totals":{"total":"1.15"},"newField":[1,2]}`
	var document Document
	if err := json.Unmarshal([]byte(body), &document); err != nil {
		t.Fatal(err)
	}
	if document.Status != DocumentStatusPendingSRI || document.Type != DocumentTypeInvoice || document.Counterparty != nil {
		t.Errorf("got %+v", document)
	}
	if document.Totals == nil || *document.Totals.Total != "1.15" {
		t.Errorf("Totals = %+v", document.Totals)
	}
	if !document.CreatedAt.Equal(time.Date(2026, 11, 13, 12, 0, 0, 123_000_000, time.UTC)) {
		t.Errorf("CreatedAt = %v", document.CreatedAt)
	}
}

func TestTheFailureCodesOfADocument(t *testing.T) {
	cases := map[string]DocumentFailureCode{
		"certificate_ruc_mismatch":   DocumentFailureCodeCertificateRUCMismatch,
		"sri_authorization_mismatch": DocumentFailureCodeSRIAuthorizationMismatch,
	}
	for code, want := range cases {
		var document Document
		body := `{"id":"d1","status":"failed","failure":{"code":"` + code + `","message":"Failed."}}`
		if err := json.Unmarshal([]byte(body), &document); err != nil {
			t.Fatal(err)
		}
		if document.Status != DocumentStatusFailed || document.Failure == nil || document.Failure.Code != want {
			t.Errorf("%s: got %+v", code, document.Failure)
		}
	}
}

func TestACertificateWithWarnings(t *testing.T) {
	client, transport, _ := testClient(t,
		respond(200, `{"id":"c1","issuerId":"i1","environment":"test","allModes":false,"status":"accepted","usable":true,
			"ruc":"1790016919001","revocation":null,"rejection":null,
			"warnings":[{"code":"ruc_mismatch","message":"This certificate is not for the issuer's RUC."},{"code":"x_new","message":"New."}],
			"createdAt":"2026-11-24T12:00:00Z","updatedAt":"2026-11-24T12:00:00Z"}`),
		respond(200, `{"id":"c2","issuerId":"i1","environment":"live","allModes":true,"status":"accepted","usable":true,
			"revocation":null,"rejection":null,"warnings":[],"createdAt":"2026-11-24T12:00:00Z","updatedAt":"2026-11-24T12:00:00Z"}`),
	)
	ctx := context.Background()
	certificate, err := client.Issuers.Certificates.Get(ctx, "i1", "c1")
	if err != nil {
		t.Fatal(err)
	}
	if len(certificate.Warnings) != 2 {
		t.Fatalf("Warnings = %+v", certificate.Warnings)
	}
	if warning := certificate.Warnings[0]; warning.Code != CertificateWarningCodeRUCMismatch || warning.Message != "This certificate is not for the issuer's RUC." {
		t.Errorf("Warnings[0] = %+v", warning)
	}
	// A code this version does not know is kept as it came.
	if certificate.Warnings[1].Code != "x_new" {
		t.Errorf("Warnings[1] = %+v", certificate.Warnings[1])
	}
	certificate, err = client.Issuers.Certificates.Get(ctx, "i1", "c2")
	if err != nil || certificate.Warnings == nil || len(certificate.Warnings) != 0 {
		t.Errorf("got %+v %v", certificate, err)
	}
	if got := transport.all()[1].URL; got != testBaseURL+"/v1/issuers/i1/certificates/c2" {
		t.Errorf("URL = %s", got)
	}
}

func TestTheHolderOfAnOnboarding(t *testing.T) {
	onboarding := func(id, holder string) string {
		return `{"id":"` + id + `","status":"ready","expiresAt":"2026-12-07T12:00:00Z",
			"certificate":{"serialNumber":"4f2a9c01","validFrom":"2026-01-05T00:00:00Z","validTo":"2028-01-05T00:00:00Z",
			"issuingCa":{"code":"SECURITY_DATA","displayName":"Security Data"},"holder":` + holder + `,
			"identification":{"ruc":"1790012345001","rucSource":"certificate","cedula":"1712345678"}},
			"createdAt":"2026-12-01T12:00:00Z","updatedAt":"2026-12-01T12:00:00Z"}`
	}
	client, transport, _ := testClient(t,
		// A legal representative whose CA put its own name in the subject's O.
		respond(200, onboarding("o1", `{"commonName":"JUAN CARLOS PEREZ LOPEZ","organization":"SECURITY DATA S.A.",
			"companyName":"SUPERMERCADOS LA PRADERA S.A.","jobTitle":"REPRESENTANTE LEGAL"}`)),
		// A natural person: no company and no job title.
		respond(200, onboarding("o2", `{"commonName":"MARIA JOSE ANDRADE","organization":null,"companyName":null,"jobTitle":null}`)),
	)
	ctx := context.Background()
	got, err := client.IssuerOnboardings.Get(ctx, "o1")
	if err != nil || got.Certificate == nil {
		t.Fatalf("got %+v %v", got, err)
	}
	holder := got.Certificate.Holder
	if holder.CompanyName == nil || *holder.CompanyName != "SUPERMERCADOS LA PRADERA S.A." {
		t.Errorf("CompanyName = %v", holder.CompanyName)
	}
	if holder.JobTitle == nil || *holder.JobTitle != "REPRESENTANTE LEGAL" {
		t.Errorf("JobTitle = %v", holder.JobTitle)
	}
	if holder.Organization == nil || *holder.Organization != "SECURITY DATA S.A." || *holder.CommonName != "JUAN CARLOS PEREZ LOPEZ" {
		t.Errorf("holder = %+v", holder)
	}
	got, err = client.IssuerOnboardings.Get(ctx, "o2")
	if err != nil || got.Certificate == nil {
		t.Fatalf("got %+v %v", got, err)
	}
	if holder := got.Certificate.Holder; holder.CompanyName != nil || holder.JobTitle != nil || holder.Organization != nil {
		t.Errorf("holder = %+v", holder)
	}
	if got := transport.all()[1].URL; got != testBaseURL+"/v1/issuer-onboardings/o2" {
		t.Errorf("URL = %s", got)
	}
}

func TestTheSRIStatus(t *testing.T) {
	client, _, _ := testClient(t,
		respond(200, `{"status":"operational","sri":{
			"test":{"status":"operational","since":"2026-11-29T03:36:39.705Z","checkedAt":"2026-12-01T11:59:49.112Z","latencyMs":462},
			"production":{"status":"outage","since":"2026-12-01T11:40:00Z","checkedAt":"2026-12-01T11:59:49.237Z","latencyMs":null}}}`),
		respond(200, `{"status":"operational","sri":{
			"test":{"status":"unknown","since":null,"checkedAt":null,"latencyMs":null},
			"production":{"status":"x_new","since":"2026-12-01T11:00:00Z","checkedAt":"2026-12-01T11:59:00Z","latencyMs":5}}}`),
	)
	ctx := context.Background()
	status, err := client.Status.Get(ctx)
	if err != nil || status.Status != StatusStatusOperational {
		t.Fatalf("got %+v %v", status, err)
	}
	test := status.SRI.Test
	if test.Status != SRIEnvironmentStatusStatusOperational || test.LatencyMs == nil || *test.LatencyMs != 462 {
		t.Errorf("Test = %+v", test)
	}
	if test.Since == nil || !test.Since.Equal(time.Date(2026, 11, 29, 3, 36, 39, 705_000_000, time.UTC)) {
		t.Errorf("Since = %v", test.Since)
	}
	if test.CheckedAt == nil || !test.CheckedAt.Equal(time.Date(2026, 12, 1, 11, 59, 49, 112_000_000, time.UTC)) {
		t.Errorf("CheckedAt = %v", test.CheckedAt)
	}
	if production := status.SRI.Production; production.Status != SRIEnvironmentStatusStatusOutage || production.LatencyMs != nil || production.Since == nil {
		t.Errorf("Production = %+v", production)
	}
	status, err = client.Status.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// Before the first check (or after 5 minutes without one) the status is unknown, without times.
	if test := status.SRI.Test; test.Status != SRIEnvironmentStatusStatusUnknown || test.Since != nil || test.CheckedAt != nil || test.LatencyMs != nil {
		t.Errorf("Test = %+v", test)
	}
	// A status this version does not know is kept as it came.
	if status.SRI.Production.Status != "x_new" {
		t.Errorf("Production = %+v", status.SRI.Production)
	}
	for value, want := range map[string]SRIEnvironmentStatusStatus{
		"operational": SRIEnvironmentStatusStatusOperational,
		"degraded":    SRIEnvironmentStatusStatusDegraded,
		"outage":      SRIEnvironmentStatusStatusOutage,
		"unknown":     SRIEnvironmentStatusStatusUnknown,
	} {
		var environment SRIEnvironmentStatus
		if err := json.Unmarshal([]byte(`{"status":"`+value+`","since":null,"checkedAt":null,"latencyMs":null}`), &environment); err != nil || environment.Status != want {
			t.Errorf("%s: got %+v %v", value, environment, err)
		}
	}
}

func TestTheQueryOfEveryParams(t *testing.T) {
	cases := []struct {
		values url.Values
		want   string
	}{
		{(*DocumentListParams)(nil).values(), ""},
		{(&DocumentListParams{}).values(), ""},
		{(&DocumentListParams{Limit: ptr(100), Type: ptr(DocumentTypeCreditNote), IssuerID: ptr("i"), CounterpartyID: ptr("c"), IssueDateTo: ptr("2026-11-30")}).values(), "counterpartyId=c&issueDateTo=2026-11-30&issuerId=i&limit=100&type=credit_note"},
		{(&EventListParams{IssuerID: ptr("i"), DocumentID: ptr("d"), CertificateID: ptr("c"), Cursor: ptr("x")}).values(), "certificateId=c&cursor=x&documentId=d&issuerId=i"},
		{(&WebhookDeliveryListParams{EventID: ptr("e")}).values(), "eventId=e"},
		{(&CertificateListParams{Limit: ptr(1)}).values(), "limit=1"},
		{(&EmissionPointListParams{Cursor: ptr("c")}).values(), "cursor=c"},
		{(&EstablishmentListParams{Limit: ptr(2)}).values(), "limit=2"},
		{(&WebhookEndpointListParams{Limit: ptr(3)}).values(), "limit=3"},
		{(&ExportListParams{IssuerID: ptr("i"), Status: ptr(ExportStatusQueued), Cursor: ptr("c"), Limit: ptr(4)}).values(), "cursor=c&issuerId=i&limit=4&status=queued"},
	}
	for index, tc := range cases {
		if got := tc.values.Encode(); got != tc.want {
			t.Errorf("case %d: %s, want %s", index, got, tc.want)
		}
	}
}

func TestSharedEnums(t *testing.T) {
	// One Go type for the values several schemas repeat.
	var document Document
	var certificate Certificate
	var thin ThinEvent
	var delivery WebhookDelivery
	document.Environment = EnvironmentLive
	certificate.Environment = document.Environment
	thin.Type = EventTypeInvoiceAuthorized
	delivery.EventType = thin.Type
	if certificate.Environment != EnvironmentLive || delivery.EventType != EventTypeInvoiceAuthorized {
		t.Fail()
	}
	endpoint := CreateWebhookEndpoint{EnabledEvents: []EnabledEvent{EnabledEventAll, EnabledEventInvoiceRejected}}
	data, _ := json.Marshal(endpoint.EnabledEvents)
	if string(data) != `["*","invoice.rejected"]` {
		t.Errorf("got %s", data)
	}
}
