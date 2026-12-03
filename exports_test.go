package flashpi

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

// queuedExportJSON is an export as POST /v1/exports answers it: everything the build fills is
// null.
const queuedExportJSON = `{"id":"e1","issuerId":"i1","environment":"test","status":"queued",
	"issueDateFrom":"2026-11-01","issueDateTo":"2026-11-30","documentCount":null,"processedCount":0,
	"xmlCount":null,"pdfCount":null,"sizeBytes":null,"failureCode":null,"createdAt":"2026-12-02T12:00:00Z",
	"startedAt":null,"completedAt":null,"expiresAt":null}`

// completedExportJSON is a completed export whose ZIP is larger than 4 GiB.
const completedExportJSON = `{"id":"e2","issuerId":"i1","environment":"live","status":"completed",
	"issueDateFrom":"2025-01-01","issueDateTo":"2025-12-31","documentCount":152,"processedCount":152,
	"xmlCount":150,"pdfCount":149,"sizeBytes":4821337000,"failureCode":null,"createdAt":"2026-12-02T12:00:00Z",
	"startedAt":"2026-12-02T12:00:05Z","completedAt":"2026-12-02T12:03:00Z","expiresAt":"2026-12-09T12:03:00Z"}`

func exportJSON(id, status string) string {
	return fmt.Sprintf(`{"id":%q,"issuerId":"i1","environment":"test","status":%q,"issueDateFrom":"2026-11-01",
		"issueDateTo":"2026-11-30","documentCount":null,"processedCount":0,"xmlCount":null,"pdfCount":null,
		"sizeBytes":null,"failureCode":null,"createdAt":"2026-12-02T12:00:00Z","startedAt":null,"completedAt":null,
		"expiresAt":null}`, id, status)
}

var exportBody = CreateExport{IssuerID: "i1", IssueDateFrom: "2026-11-01", IssueDateTo: "2026-11-30"}

func TestCreateAnExport(t *testing.T) {
	client, transport, _ := testClient(t, failNetwork("reset"), respond(202, queuedExportJSON, "Location", "/v1/exports/e1"))
	var response Response
	export, err := client.Exports.Create(context.Background(), exportBody, WithResponseInto(&response))
	if err != nil {
		t.Fatal(err)
	}
	requests := transport.all()
	if len(requests) != 2 {
		t.Fatalf("%d requests, want 2", len(requests))
	}
	for _, request := range requests {
		if request.Method != "POST" || request.URL != testBaseURL+"/v1/exports" {
			t.Errorf("sent %s %s", request.Method, request.URL)
		}
		if string(request.Body) != `{"issuerId":"i1","issueDateFrom":"2026-11-01","issueDateTo":"2026-11-30"}` {
			t.Errorf("body %s", request.Body)
		}
		if request.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Content-Type = %q", request.Header.Get("Content-Type"))
		}
		// The retry repeats the key of the first attempt, so the API queues one export.
		if request.Header.Get("Idempotency-Key") != "key-1" {
			t.Errorf("Idempotency-Key = %q", request.Header.Get("Idempotency-Key"))
		}
	}
	if response.StatusCode != 202 || response.Header.Get("Location") != "/v1/exports/e1" {
		t.Errorf("response = %+v", response)
	}
	if export.ID != "e1" || export.IssuerID != "i1" || export.Environment != EnvironmentTest || export.Status != ExportStatusQueued {
		t.Errorf("got %+v", export)
	}
	if export.IssueDateFrom != "2026-11-01" || export.IssueDateTo != "2026-11-30" || export.ProcessedCount != 0 {
		t.Errorf("got %+v", export)
	}
	if export.DocumentCount != nil || export.XMLCount != nil || export.PDFCount != nil || export.SizeBytes != nil || export.FailureCode != nil {
		t.Errorf("the counts of a queued export are not nil: %+v", export)
	}
	if export.StartedAt != nil || export.CompletedAt != nil || export.ExpiresAt != nil || !export.CreatedAt.Equal(time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)) {
		t.Errorf("the times of a queued export: %+v", export)
	}
}

func TestCreateAnExportWithYourOwnIdempotencyKey(t *testing.T) {
	client, transport, _ := testClient(t, respond(202, queuedExportJSON))
	if _, err := client.Exports.Create(context.Background(), exportBody, WithIdempotencyKey("export-2026-11")); err != nil {
		t.Fatal(err)
	}
	if got := transport.only(t).Header.Get("Idempotency-Key"); got != "export-2026-11" {
		t.Errorf("Idempotency-Key = %q", got)
	}
}

func TestGetAnExport(t *testing.T) {
	client, transport, _ := testClient(t, respond(200, completedExportJSON))
	export, err := client.Exports.Get(context.Background(), "e2")
	if err != nil {
		t.Fatal(err)
	}
	request := transport.only(t)
	if request.Method != "GET" || request.URL != testBaseURL+"/v1/exports/e2" || len(request.Body) != 0 || request.Header.Get("Idempotency-Key") != "" {
		t.Errorf("sent %s %s %q", request.Method, request.URL, request.Body)
	}
	if export.Status != ExportStatusCompleted || export.Environment != EnvironmentLive || export.ProcessedCount != 152 {
		t.Errorf("got %+v", export)
	}
	if export.DocumentCount == nil || *export.DocumentCount != 152 || export.XMLCount == nil || *export.XMLCount != 150 || export.PDFCount == nil || *export.PDFCount != 149 {
		t.Errorf("counts: %+v", export)
	}
	// More than 32 bits.
	if export.SizeBytes == nil || *export.SizeBytes != 4821337000 {
		t.Errorf("SizeBytes = %v", export.SizeBytes)
	}
	if export.StartedAt == nil || export.CompletedAt == nil || export.ExpiresAt == nil || !export.ExpiresAt.Equal(time.Date(2026, 12, 9, 12, 3, 0, 0, time.UTC)) {
		t.Errorf("times: %+v", export)
	}
}

func TestAnExportThatFailedAndAStatusThisVersionDoesNotKnow(t *testing.T) {
	failed := `{"id":"e3","issuerId":"i1","environment":"test","status":"failed","issueDateFrom":"2026-11-01",
		"issueDateTo":"2026-11-30","documentCount":10,"processedCount":4,"xmlCount":null,"pdfCount":null,
		"sizeBytes":null,"failureCode":"build_failed","createdAt":"2026-12-02T12:00:00Z",
		"startedAt":"2026-12-02T12:00:05Z","completedAt":null,"expiresAt":null}`
	client, _, _ := testClient(t, respond(200, failed), respond(200, exportJSON("e4", "archived")))
	ctx := context.Background()
	export, err := client.Exports.Get(ctx, "e3")
	if err != nil || export.Status != ExportStatusFailed || export.FailureCode == nil || *export.FailureCode != "build_failed" || export.ProcessedCount != 4 {
		t.Errorf("got %+v %v", export, err)
	}
	// A status the API adds later is kept as it came.
	export, err = client.Exports.Get(ctx, "e4")
	if err != nil || export.Status != ExportStatus("archived") {
		t.Errorf("got %+v %v", export, err)
	}
}

func TestListTheExports(t *testing.T) {
	first := fmt.Sprintf(`{"data":[%s,%s],"pagination":{"nextCursor":"c2","hasMore":true}}`, exportJSON("e1", "completed"), exportJSON("e2", "completed"))
	last := fmt.Sprintf(`{"data":[%s],"pagination":{"nextCursor":null,"hasMore":false}}`, exportJSON("e3", "completed"))
	client, transport, _ := testClient(t, respond(200, first), respond(200, last))
	params := &ExportListParams{IssuerID: ptr("i1"), Status: ptr(ExportStatusCompleted), Limit: ptr(2)}
	var ids []string
	for export, err := range client.Exports.List(context.Background(), params) {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, export.ID)
	}
	if fmt.Sprint(ids) != "[e1 e2 e3]" {
		t.Errorf("ids = %v", ids)
	}
	requests := transport.all()
	want := []string{
		"/v1/exports?issuerId=i1&limit=2&status=completed",
		"/v1/exports?cursor=c2&issuerId=i1&limit=2&status=completed",
	}
	for index, request := range requests {
		if request.Method != "GET" || request.URL != testBaseURL+want[index] {
			t.Errorf("request %d: %s %s", index, request.Method, request.URL)
		}
	}
}

func TestListPageOfExports(t *testing.T) {
	first := fmt.Sprintf(`{"data":[%s],"pagination":{"nextCursor":"c2","hasMore":true}}`, exportJSON("e1", "processing"))
	last := `{"data":[],"pagination":{"nextCursor":null,"hasMore":false}}`
	client, transport, _ := testClient(t, respond(200, first), respond(200, last))
	ctx := context.Background()
	page, err := client.Exports.ListPage(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Data) != 1 || page.Data[0].Status != ExportStatusProcessing || !page.HasMore || page.NextCursor != "c2" {
		t.Errorf("page = %+v", page)
	}
	page, err = page.NextPage(ctx)
	if err != nil || len(page.Data) != 0 || page.HasNextPage() {
		t.Errorf("page = %+v %v", page, err)
	}
	if page, err = page.NextPage(ctx); page != nil || err != nil {
		t.Errorf("after the last page: %+v %v", page, err)
	}
	requests := transport.all()
	if len(requests) != 2 || requests[0].URL != testBaseURL+"/v1/exports" || requests[1].URL != testBaseURL+"/v1/exports?cursor=c2" {
		t.Errorf("requests = %+v", requests)
	}
}

func TestTheDownloadLinkOfAnExport(t *testing.T) {
	link := `{"url":"https://flashpi-exports.s3.us-east-1.amazonaws.com/live/e2.zip?X-Amz-Signature=abc",
		"expiresAt":"2026-12-02T12:08:00Z","filename":"flashpi-export-1790012345001-2025-01-01-2025-12-31.zip"}`
	client, transport, _ := testClient(t, respond(200, link))
	download, err := client.Exports.DownloadLink(context.Background(), "e2")
	if err != nil {
		t.Fatal(err)
	}
	request := transport.only(t)
	if request.Method != "GET" || request.URL != testBaseURL+"/v1/exports/e2/download" || len(request.Body) != 0 {
		t.Errorf("sent %s %s %q", request.Method, request.URL, request.Body)
	}
	if request.Header.Get("Accept") != "application/json" || request.Header.Get("Idempotency-Key") != "" {
		t.Errorf("headers = %v", request.Header)
	}
	if download.URL != "https://flashpi-exports.s3.us-east-1.amazonaws.com/live/e2.zip?X-Amz-Signature=abc" ||
		download.Filename != "flashpi-export-1790012345001-2025-01-01-2025-12-31.zip" ||
		!download.ExpiresAt.Equal(time.Date(2026, 12, 2, 12, 8, 0, 0, time.UTC)) {
		t.Errorf("got %+v", download)
	}
}

func TestTheRefusalsOfExports(t *testing.T) {
	ctx := context.Background()

	client, transport, _ := testClient(t, problem(409, "export_in_progress"))
	_, err := client.Exports.Create(ctx, exportBody)
	conflict := mustAs[*ConflictError](t, err)
	if conflict.Code != ErrorCodeExportInProgress || conflict.IdempotencyKey != "key-1" || len(transport.all()) != 1 {
		t.Errorf("got %q (key %q) after %d requests", conflict.Code, conflict.IdempotencyKey, len(transport.all()))
	}

	client, transport, _ = testClient(t, problem(422, "validation_failed"))
	_, err = client.Exports.Create(ctx, CreateExport{IssuerID: "i1", IssueDateFrom: "2026-12-31", IssueDateTo: "2026-11-01"})
	if invalid := mustAs[*UnprocessableEntityError](t, err); invalid.Code != ErrorCodeValidationFailed || len(transport.all()) != 1 {
		t.Errorf("got %q after %d requests", invalid.Code, len(transport.all()))
	}

	client, transport, _ = testClient(t, problem(409, "export_not_ready"))
	_, err = client.Exports.DownloadLink(ctx, "e1")
	if notReady := mustAs[*ConflictError](t, err); notReady.Code != ErrorCodeExportNotReady || len(transport.all()) != 1 {
		t.Errorf("got %q after %d requests", notReady.Code, len(transport.all()))
	}

	// 410 has no type of its own: it is an *APIError, and it is not retried.
	client, transport, _ = testClient(t, problem(410, "export_expired"))
	_, err = client.Exports.DownloadLink(ctx, "e1")
	expired := mustAs[*APIError](t, err)
	if expired.Status != 410 || expired.Code != ErrorCodeExportExpired || len(transport.all()) != 1 {
		t.Errorf("got %d %q after %d requests", expired.Status, expired.Code, len(transport.all()))
	}
}

func TestAnExportEvent(t *testing.T) {
	for _, tc := range []struct {
		body string
		want ExportEventType
	}{
		{`{"id":"evt_x1","type":"export.completed","environment":"live","createdAt":"2026-12-02T12:03:01Z","data":` + completedExportJSON + `}`, ExportEventTypeExportCompleted},
		{`{"id":"evt_x2","type":"export.failed","environment":"test","createdAt":"2026-12-02T12:03:01Z","data":` + exportJSON("e3", "failed") + `}`, ExportEventTypeExportFailed},
	} {
		// From a webhook...
		body := []byte(tc.body)
		received, err := UnwrapWebhook(body, signedHeaders(body), webhookSecret, WithNow(webhookNow))
		if err != nil {
			t.Fatal(err)
		}
		// ... and from the API.
		client, _, _ := testClient(t, respond(200, tc.body))
		read, err := client.Events.Get(context.Background(), "evt")
		if err != nil {
			t.Fatal(err)
		}
		for _, event := range []WebhookEvent{received, read} {
			export, ok := event.(*ExportEvent)
			if !ok {
				t.Fatalf("got %T", event)
			}
			if export.Type != tc.want || export.Data.IssuerID != "i1" || export.Info().Type != EventType(tc.want) {
				t.Errorf("got %+v", export)
			}
		}
	}
	body := []byte(`{"id":"evt_x1","type":"export.completed","environment":"live","createdAt":"2026-12-02T12:03:01Z","data":` + completedExportJSON + `}`)
	event, _ := UnwrapWebhook(body, signedHeaders(body), webhookSecret, WithNow(webhookNow))
	export := event.(*ExportEvent)
	if export.Data.Status != ExportStatusCompleted || export.Data.SizeBytes == nil || *export.Data.SizeBytes != 4821337000 {
		t.Errorf("data = %+v", export.Data)
	}
	info := export.Info()
	if info.ID != "evt_x1" || info.Type != EventTypeExportCompleted || info.Environment != EnvironmentLive || !info.CreatedAt.Equal(time.Date(2026, 12, 2, 12, 3, 1, 0, time.UTC)) {
		t.Errorf("Info() = %+v", info)
	}
	if _, isEvent := event.(Event); !isEvent {
		t.Error("an export event is not an Event")
	}
}

func TestTheNewEventTypes(t *testing.T) {
	// certificate.deleted is a certificate event, with the deleted certificate as its data.
	body := []byte(`{"id":"evt_c1","type":"certificate.deleted","environment":"live","createdAt":"2026-12-02T15:04:06Z","data":` + deletedCertificateJSON + `}`)
	event, err := UnwrapWebhook(body, signedHeaders(body), webhookSecret, WithNow(webhookNow))
	if err != nil {
		t.Fatal(err)
	}
	certificate, ok := event.(*CertificateEvent)
	if !ok || certificate.Type != CertificateEventTypeCertificateDeleted || certificate.Data.Status != CertificateStatusDeleted || certificate.Data.DeletedAt == nil {
		t.Errorf("got %#v", event)
	}
	// In thin mode an export event has no data.
	body = []byte(`{"id":"evt_x3","type":"export.failed","environment":"test","createdAt":"2026-12-02T12:03:01Z"}`)
	event, err = UnwrapWebhook(body, signedHeaders(body), webhookSecret, WithNow(webhookNow))
	if thin, ok := event.(*ThinEvent); err != nil || !ok || thin.Type != EventTypeExportFailed {
		t.Errorf("got %#v %v", event, err)
	}
	// An endpoint can subscribe to them, and the events list filters by them.
	enabled, _ := json.Marshal([]EnabledEvent{EnabledEventCertificateDeleted, EnabledEventExportCompleted, EnabledEventExportFailed})
	if string(enabled) != `["certificate.deleted","export.completed","export.failed"]` {
		t.Errorf("got %s", enabled)
	}
	if got := (&EventListParams{Type: ptr(EventTypeExportCompleted)}).values().Encode(); got != "type=export.completed" {
		t.Errorf("query = %s", got)
	}
}
