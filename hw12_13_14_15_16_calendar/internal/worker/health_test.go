package worker

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	s, err := health("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	defer s.Close()

	w := httptest.NewRecorder()
	s.Handler.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))

	if w.Code != http.StatusNoContent {
		t.Fatal(w.Code)
	}
}
