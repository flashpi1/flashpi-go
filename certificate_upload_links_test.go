package flashpi

import (
	"context"
	"testing"
	"time"
)

// uploadLinkJSON is a link as the API answers it, with its url and authorization.
func uploadLinkJSON(status, url, authorization string) string {
	return `{"id":"l1","issuerId":"i1","environment":"live","status":"` + status + `","url":` + url + `,
	"attemptsLeft":10,"certificateId":null,"authorization":` + authorization + `,"expiresAt":"2027-01-06T15:00:00Z",
	"usedAt":null,"revokedAt":null,"createdAt":"2026-12-30T15:00:00Z"}`
}

func TestCreateACertificateUploadLink(t *testing.T) {
	const url = "https://flashpi.com.ec/app/certificate-upload#token=t0k3n"
	client, transport, _ := testClient(t, respond(201, uploadLinkJSON("active", `"`+url+`"`, "null")))
	link, err := client.Issuers.CertificateUploadLinks.Create(context.Background(), "i/1")
	if err != nil {
		t.Fatal(err)
	}
	request := transport.only(t)
	if request.Method != "POST" || request.URL != testBaseURL+"/v1/issuers/i%2F1/certificate-upload-links" {
		t.Errorf("sent %s %s", request.Method, request.URL)
	}
	if len(request.Body) != 0 || request.Header.Get("Idempotency-Key") == "" {
		t.Errorf("sent the body %q with the key %q", request.Body, request.Header.Get("Idempotency-Key"))
	}
	if link.URL == nil || *link.URL != url || link.Status != CertificateUploadLinkStatusActive || link.AttemptsLeft != 10 {
		t.Errorf("got %+v", link)
	}
	if !link.ExpiresAt.Equal(time.Date(2027, 1, 6, 15, 0, 0, 0, time.UTC)) || link.Authorization != nil {
		t.Errorf("got %+v", link)
	}
}

func TestARetriedCertificateUploadLinkHasNoURL(t *testing.T) {
	// The first answer is lost: the retry sends the same key and Flashpi, which does not keep the
	// address, answers the link without it.
	client, transport, _ := testClient(t, respond(502, ""), respond(201, uploadLinkJSON("active", "null", "null")))
	link, err := client.Issuers.CertificateUploadLinks.Create(context.Background(), "i1")
	if err != nil || link.URL != nil {
		t.Fatalf("got %+v %v", link, err)
	}
	sent := transport.all()
	if len(sent) != 2 || sent[0].Header.Get("Idempotency-Key") != sent[1].Header.Get("Idempotency-Key") {
		t.Errorf("sent %d requests", len(sent))
	}
}

func TestTheAuthorizationOfAUsedCertificateUploadLink(t *testing.T) {
	client, _, _ := testClient(t, respond(200, uploadLinkJSON("used", "null",
		`{"acceptedAt":"2026-12-31T10:00:00Z","version":"2026-12-30","text":"Autorizo.","ipAddress":null}`)))
	link, err := client.Issuers.CertificateUploadLinks.Get(context.Background(), "i1", "l1")
	if err != nil || link.Status != CertificateUploadLinkStatusUsed || link.Authorization == nil {
		t.Fatalf("got %+v %v", link, err)
	}
	if got := link.Authorization; got.Text != "Autorizo." || got.Version != "2026-12-30" || got.IPAddress != nil {
		t.Errorf("Authorization = %+v", got)
	}
}

func TestRevokeACertificateUploadLink(t *testing.T) {
	client, _, _ := testClient(t, respond(200, uploadLinkJSON("revoked", "null", "null")))
	link, err := client.Issuers.CertificateUploadLinks.Revoke(context.Background(), "i1", "l1")
	if err != nil || link.Status != CertificateUploadLinkStatusRevoked {
		t.Errorf("got %+v %v", link, err)
	}
	// It answers the link, so a 404 after a lost answer is a real one.
	client, _, _ = testClient(t, respond(502, ""), problem(404, "not_found"))
	if _, err = client.Issuers.CertificateUploadLinks.Revoke(context.Background(), "i1", "l1"); err == nil {
		t.Error("a 404 was taken for a revoked link")
	}
}

func TestListCertificateUploadLinks(t *testing.T) {
	page := `{"data":[` + uploadLinkJSON("used", "null", "null") + `],"pagination":{"nextCursor":null,"hasMore":false}}`
	client, _, _ := testClient(t, respond(200, page))
	count := 0
	for link, err := range client.Issuers.CertificateUploadLinks.List(context.Background(), "i1", nil) {
		if err != nil || link.ID != "l1" {
			t.Fatalf("got %+v %v", link, err)
		}
		count++
	}
	if count != 1 {
		t.Errorf("walked %d links", count)
	}
	for _, err := range client.Issuers.CertificateUploadLinks.List(context.Background(), "", nil) {
		if err == nil {
			t.Error("an empty issuer id was sent")
		}
	}
	if _, err := client.Issuers.CertificateUploadLinks.ListPage(context.Background(), "", nil); err == nil {
		t.Error("an empty issuer id was sent")
	}
	if _, err := client.Issuers.CertificateUploadLinks.Revoke(context.Background(), "i1", ""); err == nil {
		t.Error("an empty link id was sent")
	}
}
