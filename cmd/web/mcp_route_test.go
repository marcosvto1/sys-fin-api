package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMountMCP(t *testing.T) {
	handler := func(status int) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) })
	}
	rest, mcp := handler(http.StatusNotFound), handler(http.StatusAccepted)
	for _, test := range []struct {
		path string
		mcp  http.Handler
		want int
	}{
		{"/mcp", mcp, http.StatusAccepted},
		{"/mcp", nil, http.StatusNotFound},
		{"/mcp/sse", mcp, http.StatusNotFound},
		{"/api/v1/transactions/", mcp, http.StatusNotFound},
	} {
		rec := httptest.NewRecorder()
		mountMCP(rest, test.mcp).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, test.path, nil))
		if rec.Code != test.want {
			t.Errorf("%s: got %d, want %d", test.path, rec.Code, test.want)
		}
	}
}
