package client

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAuthorizationHeader(t *testing.T) {
	for name, tc := range map[string]struct {
		opts Options
		want string
	}{
		"authentik access token": {Options{Token: "eyJhbGciOi.access.token"}, "Bearer eyJhbGciOi.access.token"}, // nosec GOSEC-G101 -- fake credential in a test fixture
		"session jwt":            {Options{Token: "eyJhbGciOi.jwt"}, "Bearer eyJhbGciOi.jwt"},                   // nosec GOSEC-G101 -- fake credential in a test fixture
		"api key":                {Options{APIKey: "abc123", OrgID: "org-1"}, "ApiKey org-1:abc123"},            // nosec GOSEC-G101 -- fake credential in a test fixture
		// The CLI normalises a key that already carries the org prefix.
		"api key with org prefix":  {Options{APIKey: "org-1:abc123", OrgID: "org-1"}, "ApiKey org-1:abc123"},       // nosec GOSEC-G101 -- fake credential in a test fixture
		"api key with another org": {Options{APIKey: "org-2:abc123", OrgID: "org-1"}, "ApiKey org-1:org-2:abc123"}, // nosec GOSEC-G101 -- fake credential in a test fixture
		"api key without org":      {Options{APIKey: "abc123"}, ""},                                                // nosec GOSEC-G101 -- fake credential in a test fixture
		"org without api key":      {Options{OrgID: "org-1"}, ""},
		"token wins over api key":  {Options{Token: "t", APIKey: "k", OrgID: "o"}, "Bearer t"},
		"nothing":                  {Options{}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			if got := New(tc.opts).authorization(); got != tc.want {
				t.Errorf("Authorization = %q, want %q", got, tc.want)
			}
		})
	}
}

// The header reaches the wire, and a client with no credential sends none.
func TestAuthorizationIsSent(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("Authorization")
		io.WriteString(w, `{}`) // nosec GOSEC-G705 -- test server writes fixed JSON to a Go client, not HTML
	}))
	defer srv.Close()
	for want, o := range map[string]Options{
		"ApiKey org-1:abc": {APIKey: "abc", OrgID: "org-1"}, // nosec GOSEC-G101 -- fake credential in a test fixture
		"Bearer tok":       {Token: "tok"},                  // nosec GOSEC-G101 -- fake credential in a test fixture
		"":                 {},
	} {
		o.Endpoint = srv.URL
		if _, err := New(o).request(t.Context(), http.MethodGet, "/config/kinds", nil, nil, "application/json"); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("sent %q, want %q", got, want)
		}
	}
}

func TestDefaults(t *testing.T) {
	c := New(Options{})
	if c.endpoint != DefaultEndpoint || c.Manager() != DefaultManager {
		t.Fatalf("endpoint %q manager %q", c.endpoint, c.Manager())
	}
	if New(Options{Endpoint: "https://x.test/v1/"}).endpoint != "https://x.test/v1" {
		t.Fatal("trailing slash kept")
	}
}

func TestObjectRoundTrip(t *testing.T) {
	var gotPath, gotBody, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery = r.URL.EscapedPath(), r.URL.RawQuery
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		gotBody = string(b)
		switch r.Method {
		case http.MethodGet:
			doc := `{"apiVersion":"vulnetix.com/v1","kind":"QualityGate","metadata":{"name":"default"},"spec":{"cooldownDays":9007199254740993}}`
			io.WriteString(w, `{"document":`+doc+`,"status":{"phase":"Applied","manager":"gitops:acme/config","objectUuid":"u1"}}`) // nosec GOSEC-G705 -- test server writes fixed JSON to a Go client, not HTML
		case http.MethodPut:
			io.WriteString(w, `{"document":{"apiVersion":"vulnetix.com/v1","kind":"QualityGate","metadata":{"name":"default"},"spec":{}}}`) // nosec GOSEC-G705 -- test server writes fixed JSON to a Go client, not HTML
		case http.MethodDelete:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	c := New(Options{Endpoint: srv.URL, APIKey: "k", OrgID: "o", Manager: "terraform"})
	ctx := t.Context()

	o, err := c.GetObject(ctx, "QualityGate", "default")
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/config/objects/QualityGate/default" || o.Status.Manager != "gitops:acme/config" || o.Status.ObjectUUID != "u1" {
		t.Fatalf("path %s object %+v", gotPath, o)
	}
	// Integers survive above 2^53.
	if n, _ := o.Document.Spec["cooldownDays"].(json.Number); n.String() != "9007199254740993" {
		t.Fatalf("cooldownDays = %v", o.Document.Spec["cooldownDays"])
	}

	_, err = c.PutObject(ctx, Document{Kind: "QualityGate", Metadata: Metadata{Name: "default"}, Spec: map[string]any{"severity": "high"}})
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(gotBody), &body); err != nil { // nosec GOSEC-G709 -- encoding/json in a test fake
		t.Fatalf("PUT body %s: %v", gotBody, err)
	}
	doc := body["document"].(map[string]any)
	if body["manager"] != "terraform" || doc["apiVersion"] != APIVersion || doc["spec"].(map[string]any)["severity"] != "high" {
		t.Fatalf("PUT body %s", gotBody)
	}

	if err := c.DeleteObject(ctx, "Widget", "a b"); err != nil {
		t.Fatalf("deleting an absent object: %v", err)
	}
	if gotPath != "/config/objects/Widget/a%20b" || gotQuery != "manager=terraform" {
		t.Fatalf("DELETE %s?%s", gotPath, gotQuery)
	}
}

func TestErrors(t *testing.T) {
	status, body := 0, ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		io.WriteString(w, body) // nosec GOSEC-G705 -- test server writes fixed JSON to a Go client, not HTML
	}))
	defer srv.Close()
	c := New(Options{Endpoint: srv.URL})

	status, body = http.StatusNotFound, `{"error":"not found"}`
	if _, err := c.GetObject(t.Context(), "QualityGate", "default"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("404: %v", err)
	}

	status, body = http.StatusUnprocessableEntity, `{"error":"plan_blocked","message":"owned by gitops:acme/config","problems":[{"index":0,"kind":"QualityGate","name":"default","message":"spec.severity: bad"}]}`
	_, err := c.PutObject(t.Context(), Document{Kind: "QualityGate", Metadata: Metadata{Name: "default"}})
	var ae *APIError
	if !errors.As(err, &ae) || ae.Status != 422 || !strings.Contains(ae.Message, "plan_blocked: owned by gitops:acme/config") || !strings.Contains(ae.Message, "QualityGate/default spec.severity: bad") {
		t.Fatalf("422: %v", err)
	}

	status, body = http.StatusBadGateway, "upstream down"
	if _, err := c.ListKinds(t.Context()); err == nil || !strings.Contains(err.Error(), "HTTP 502: upstream down") {
		t.Fatalf("502: %v", err)
	}

	status, body = http.StatusOK, `{"planLocked":true,"requiredPlan":"pro","feeds":[]}`
	if _, err := c.ListFeeds(t.Context()); !errors.Is(err, ErrPlanLocked) {
		t.Fatalf("plan locked: %v", err)
	}
}
