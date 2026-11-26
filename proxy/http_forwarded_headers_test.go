package proxy

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestHTTPProxyKeepsForwardedHeaders(t *testing.T) {
	var got http.Header
	backend := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = r.Header.Clone()
	}))
	defer backend.Close()

	target, err := url.Parse(backend.URL)
	if err != nil {
		t.Fatal(err)
	}

	// What an upstream load balancer sends, after addHeaders has run.
	want := map[string]string{
		"X-Forwarded-Proto": "https",
		"X-Forwarded-Host":  "app.example.com",
		"Forwarded":         "for=203.0.113.7; proto=https",
	}
	request := httptest.NewRequest(http.MethodGet, "http://internal.example/", nil)
	for name, value := range want {
		request.Header.Set(name, value)
	}

	newHTTPProxy(target, http.DefaultTransport, 0).ServeHTTP(httptest.NewRecorder(), request)

	for name, value := range want {
		if got.Get(name) != value {
			t.Errorf("backend got %s = %q, want %q", name, got.Get(name), value)
		}
	}
}
