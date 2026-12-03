package flashpi

import (
	"context"
	"testing"
	"time"
)

// deletedCertificateJSON is a certificate as DELETE /v1/issuers/{id}/certificates/{id} answers it.
const deletedCertificateJSON = `{"id":"c1","issuerId":"i1","environment":"live","allModes":true,"status":"deleted",
	"usable":false,"subject":"CN=ANA PEREZ","issuedBy":"CN=AUTORIDAD","serialNumber":"0a1b","validFrom":"2026-01-01T00:00:00Z",
	"validUntil":"2028-01-01T00:00:00Z","sha256Fingerprint":"ab12","ruc":"1790016919001","revocation":null,"rejection":null,
	"warnings":[],"deletedAt":"2026-12-02T15:04:05Z","createdAt":"2026-11-24T12:00:00Z","updatedAt":"2026-12-02T15:04:05Z"}`

func TestDeleteACertificate(t *testing.T) {
	client, transport, _ := testClient(t, respond(200, deletedCertificateJSON))
	var response Response
	certificate, err := client.Issuers.Certificates.Delete(context.Background(), "i1", "c/1", WithResponseInto(&response))
	if err != nil {
		t.Fatal(err)
	}
	request := transport.only(t)
	if request.Method != "DELETE" || request.URL != testBaseURL+"/v1/issuers/i1/certificates/c%2F1" {
		t.Errorf("sent %s %s", request.Method, request.URL)
	}
	if len(request.Body) != 0 || request.Header.Get("Content-Type") != "" || request.Header.Get("Idempotency-Key") != "" {
		t.Errorf("sent the body %q with %q and the key %q", request.Body, request.Header.Get("Content-Type"), request.Header.Get("Idempotency-Key"))
	}
	if request.Header.Get("Accept") != "application/json" {
		t.Errorf("Accept = %q", request.Header.Get("Accept"))
	}
	if certificate.Status != CertificateStatusDeleted || certificate.Usable || !certificate.AllModes {
		t.Errorf("got %+v", certificate)
	}
	if certificate.DeletedAt == nil || !certificate.DeletedAt.Equal(time.Date(2026, 12, 2, 15, 4, 5, 0, time.UTC)) {
		t.Errorf("DeletedAt = %v", certificate.DeletedAt)
	}
	if response.StatusCode != 200 {
		t.Errorf("response = %+v", response)
	}
}

func TestACertificateThatWasNotDeleted(t *testing.T) {
	client, _, _ := testClient(t, respond(200, `{"id":"c1","status":"accepted","deletedAt":null,"warnings":[]}`))
	certificate, err := client.Issuers.Certificates.Get(context.Background(), "i1", "c1")
	if err != nil || certificate.Status != CertificateStatusAccepted || certificate.DeletedAt != nil {
		t.Errorf("got %+v %v", certificate, err)
	}
}

func TestTheRefusalsOfACertificateDelete(t *testing.T) {
	ctx := context.Background()
	client, transport, _ := testClient(t, problem(409, "certificate_in_use"))
	_, err := client.Issuers.Certificates.Delete(ctx, "i1", "c1")
	conflict := mustAs[*ConflictError](t, err)
	if conflict.Code != ErrorCodeCertificateInUse || len(transport.all()) != 1 {
		t.Errorf("got %q after %d requests", conflict.Code, len(transport.all()))
	}
	client, transport, _ = testClient(t, problem(403, "live_key_required"))
	_, err = client.Issuers.Certificates.Delete(ctx, "i1", "c1")
	denied := mustAs[*PermissionDeniedError](t, err)
	if denied.Code != ErrorCodeLiveKeyRequired || len(transport.all()) != 1 {
		t.Errorf("got %q after %d requests", denied.Code, len(transport.all()))
	}
}

func TestADeleteWhoseP12WasNotErasedIsRetried(t *testing.T) {
	// The API deleted the certificate but could not erase its .p12 yet: deleting it again
	// finishes the job and answers the deleted certificate.
	client, transport, _ := testClient(t, problem(503, "service_unavailable"), respond(200, deletedCertificateJSON))
	certificate, err := client.Issuers.Certificates.Delete(context.Background(), "i1", "c1")
	if err != nil || certificate.Status != CertificateStatusDeleted {
		t.Fatalf("got %+v %v", certificate, err)
	}
	requests := transport.all()
	if len(requests) != 2 || requests[1].Method != "DELETE" || requests[1].URL != requests[0].URL {
		t.Errorf("requests = %+v", requests)
	}
}

func TestACertificateDeleteRetriedThatFindsNothingIsNotFound(t *testing.T) {
	// Deleting a deleted certificate answers it again, so a 404 on a retry is a real 404, not
	// the answer of a DELETE that was lost.
	client, transport, _ := testClient(t, failNetwork("reset"), problem(404, "not_found"))
	_, err := client.Issuers.Certificates.Delete(context.Background(), "i1", "c1")
	mustAs[*NotFoundError](t, err)
	if len(transport.all()) != 2 {
		t.Errorf("%d requests, want 2", len(transport.all()))
	}
}
