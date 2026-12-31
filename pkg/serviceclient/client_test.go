package serviceclient

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientSendsTokenAndDecodes(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Service-Token") != "secret" || r.URL.Path != "/internal/users/find" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_, _ = w.Write([]byte(`{"name":"Ana"}`))
	}))
	defer server.Close()

	var result struct{ Name string }
	err := New(server.URL+"/", "secret").Post("/internal/users/find", map[string]string{"email": "ana@example.com"}, &result)
	if err != nil || result.Name != "Ana" {
		t.Fatalf("result = %+v, err = %v", result, err)
	}
}

func TestHasCodeIgnoresAnswersWithoutTheCode(t *testing.T) {
	body := ""
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()
	client := New(server.URL, "secret")

	if err := client.Get("/", nil); err == nil || HasCode(err, "user_not_found") {
		t.Fatalf("a plain 404 was taken for a missing user: %v", err)
	}

	body = `{"code":"user_not_found"}`
	if err := client.Get("/", nil); !HasCode(err, "user_not_found") {
		t.Fatalf("err = %v, want user_not_found", err)
	}
}
