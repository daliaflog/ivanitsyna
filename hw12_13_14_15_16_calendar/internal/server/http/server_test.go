package internalhttp

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/app"
	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/storage/memory"
)

func TestRoutes(t *testing.T) {
	h := New("", app.App{Store: memorystorage.New()}).Handler
	body := `{"ID":"a","UserID":"u","Title":"x","Start":"2026-01-01T10:00:00Z","End":"2026-01-01T11:00:00Z"}`

	for _, tc := range []struct {
		method, path, data string
		code               int
	}{
		{"POST", "/events", "{", 400},
		{"POST", "/events", body, 204},
		{"POST", "/events", body, 409},
		{"PUT", "/events/a", body, 400},
		{"PUT", "/events/a?user_id=b", body, 400},
		{"PUT", "/events/a?user_id=b", strings.Replace(body, "\"u\"", "\"b\"", 1), 404},
		{"DELETE", "/events/a", "", 400},
		{"DELETE", "/events/a?user_id=b", "", 404},
		{"PUT", "/events/a?user_id=u", body, 204},
		{"GET", "/events/day?date=2026-01-01", "", 200},
		{"GET", "/events/week", "", 400},
		{"DELETE", "/events/a?user_id=u", "", 204},
		{"DELETE", "/events/a?user_id=u", "", 404},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.data)))

		if w.Code != tc.code {
			t.Fatal(tc, w.Code)
		}
	}
}
