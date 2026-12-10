package httpapi

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"rulda/backend/internal/store"
)

func newTestServer(t *testing.T, perMinute int) (*httptest.Server, *store.Store) {
	return newTestServerWithFrontend(t, perMinute, "")
}

func newTestServerWithFrontend(t *testing.T, perMinute int, frontendDir string) (*httptest.Server, *store.Store) {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })

	h := NewHandler(Options{
		Store:            st,
		Logger:           slog.New(slog.NewTextHandler(io.Discard, nil)),
		FrontendDir:      frontendDir,
		SignupsPerMinute: perMinute,
	})
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv, st
}

func post(t *testing.T, srv *httptest.Server, body string) *http.Response {
	t.Helper()
	resp, err := http.Post(srv.URL+"/api/signups", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func TestCreateSignup(t *testing.T) {
	srv, st := newTestServer(t, 100)

	tests := []struct {
		name string
		body string
		want int
	}{
		{"phone", `{"contact":"90 123 45 67"}`, http.StatusCreated},
		{"same phone typed differently", `{"contact":"+998 (90) 123-45-67"}`, http.StatusOK},
		{"telegram", `{"contact":"@Aziz_19"}`, http.StatusCreated},
		{"invalid contact", `{"contact":"hello"}`, http.StatusUnprocessableEntity},
		{"empty contact", `{"contact":""}`, http.StatusUnprocessableEntity},
		{"unknown field", `{"contact":"@aziz_19","admin":true}`, http.StatusBadRequest},
		{"not JSON", `contact=@aziz_19`, http.StatusBadRequest},
		{"honeypot", `{"contact":"@spam_bot","website":"http://spam"}`, http.StatusCreated},
		{"oversized body", `{"contact":"` + strings.Repeat("9", 2000) + `"}`, http.StatusBadRequest},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if resp := post(t, srv, tc.body); resp.StatusCode != tc.want {
				b, _ := io.ReadAll(resp.Body)
				t.Fatalf("status = %d, want %d; body %s", resp.StatusCode, tc.want, b)
			}
		})
	}

	// Only the real phone and Telegram contacts are stored; the honeypot is not.
	got, err := st.ListSignups(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Contact != "+998901234567" || got[1].Contact != "@aziz_19" {
		t.Fatalf("stored signups = %+v", got)
	}
}

func TestCreateSignupRequiresJSONContentType(t *testing.T) {
	srv, _ := newTestServer(t, 100)
	resp, err := http.Post(srv.URL+"/api/signups", "text/plain", strings.NewReader(`{"contact":"@aziz_19"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("status = %d, want 415", resp.StatusCode)
	}
}

func TestCreateSignupRateLimit(t *testing.T) {
	srv, _ := newTestServer(t, 2)
	for i, want := range []int{http.StatusCreated, http.StatusOK, http.StatusTooManyRequests} {
		if resp := post(t, srv, `{"contact":"@aziz_19"}`); resp.StatusCode != want {
			t.Fatalf("request %d: status = %d, want %d", i+1, resp.StatusCode, want)
		}
	}
}

func TestHealthz(t *testing.T) {
	srv, _ := newTestServer(t, 1)
	resp, err := http.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
}

func TestServesFrontendAlongsideAPI(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<h1>Rulda</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	srv, _ := newTestServerWithFrontend(t, 100, dir)

	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "Rulda") {
		t.Fatalf("GET / = %d %q", resp.StatusCode, body)
	}

	// The API still answers with the frontend mounted at "/".
	if resp := post(t, srv, `{"contact":"@aziz_19"}`); resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/signups = %d, want 201", resp.StatusCode)
	}

	// Static files are read-only.
	resp, err = http.Post(srv.URL+"/index.html", "text/plain", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("POST /index.html = %d, want 405", resp.StatusCode)
	}
}

func TestUnknownAPIRoute(t *testing.T) {
	srv, _ := newTestServer(t, 1)
	resp, err := http.Get(srv.URL + "/api/nope")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
}
