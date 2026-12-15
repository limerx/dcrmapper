package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSearchIPStaysLocalAndValidatesInput(t *testing.T) {
	for _, test := range []struct {
		remote string
		body   string
		want   int
	}{
		{"198.51.100.1:5000", `{"ip":"127.0.0.1"}`, http.StatusForbidden},
		{"127.0.0.1:5000", `{"ip":"invalid"}`, http.StatusBadRequest},
		{"[::1]:5000", `{"ip":"invalid"}`, http.StatusBadRequest},
	} {
		response := httptest.NewRecorder()
		context, _ := gin.CreateTestContext(response)
		context.Request = httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8112/api/search-ip", strings.NewReader(test.body))
		context.Request.RemoteAddr = test.remote
		context.Request.Header.Set("Content-Type", "application/json")
		searchIP(context)
		if response.Code != test.want {
			t.Errorf("remote=%s: status=%d, want=%d", test.remote, response.Code, test.want)
		}
	}
}

func TestSameSiteOriginAcceptsHTTPSTunnel(t *testing.T) {
	for _, test := range []struct {
		origin string
		want   bool
	}{
		{"https://mapper.example", true},
		{"http://mapper.example", true},
		{"https://other.example", false},
		{"https://mapper.example.evil", false},
		{"null", false},
	} {
		if got := sameSiteOrigin(test.origin, "mapper.example"); got != test.want {
			t.Errorf("origin %q: got %v, want %v", test.origin, got, test.want)
		}
	}
}

func TestLocalPlaceIPsRejectsRemoteRequests(t *testing.T) {
	response := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(response)
	context.Request = httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8112/api/local-place-ips", strings.NewReader(`{"country":"France","city":"Paris","lat":48.9,"lon":2.3}`))
	context.Request.RemoteAddr = "198.51.100.1:5000"
	context.Request.Header.Set("Content-Type", "application/json")
	localPlaceIPs(context)
	if response.Code != http.StatusForbidden {
		t.Fatalf("remote status = %d", response.Code)
	}
}
