package web

import (
	"io"
	"net/http/httptest"
	"testing"
)

// TestIndexNowKeyFile: the engines fetch /<key>.txt and compare its body with
// the submitted key, so it must be text/plain and exactly the 32 characters.
func TestIndexNowKeyFile(t *testing.T) {
	w := httptest.NewRecorder()
	handleIndexNowKey(w, httptest.NewRequest("GET", "/71f79f7dcca64ed3958e614f1b2aea00.txt", nil))
	b, _ := io.ReadAll(w.Body)
	if string(b) != "71f79f7dcca64ed3958e614f1b2aea00" || w.Header().Get("Content-Type") != "text/plain; charset=utf-8" {
		t.Errorf("key file: %q (%s)", b, w.Header().Get("Content-Type"))
	}
	if IndexNowKeyPath != "/71f79f7dcca64ed3958e614f1b2aea00.txt" {
		t.Errorf("IndexNowKeyPath = %q", IndexNowKeyPath)
	}
}
