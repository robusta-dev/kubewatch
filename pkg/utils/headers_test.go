package utils

import (
	"net/http"
	"testing"
)

func TestSetHeaders(t *testing.T) {
	t.Setenv("KW_TEST_TOKEN", "example-value")

	req, _ := http.NewRequest("POST", "http://example", nil)
	SetHeaders(req, map[string]string{"Authorization": "Bearer {{ env.KW_TEST_TOKEN }}", "X-Static": "static"})

	if req.Header.Get("Authorization") != "Bearer example-value" || req.Header.Get("X-Static") != "static" {
		t.Fatalf("unexpected headers: %v", req.Header)
	}
}
