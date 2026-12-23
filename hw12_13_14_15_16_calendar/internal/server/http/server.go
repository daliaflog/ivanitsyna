package internalhttp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/app"
	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/storage"
)

// New создаёт HTTP-сервер календаря.
func New(addr string, service app.App) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("Hello, world!")) })
	mux.HandleFunc("POST /events", save(service.Create))
	mux.HandleFunc("PUT /events/{id}", save(service.Update))
	mux.HandleFunc("DELETE /events/{id}", func(w http.ResponseWriter, r *http.Request) {
		userID := r.URL.Query().Get("user_id")
		if userID == "" {
			respond(w, nil, storage.ErrInvalid)
			return
		}

		respond(w, nil, service.Delete(r.Context(), r.PathValue("id"), userID))
	})
	mux.HandleFunc("GET /events/{period}", func(w http.ResponseWriter, r *http.Request) {
		date, err := time.Parse(time.DateOnly, r.URL.Query().Get("date"))
		if err != nil {
			respond(w, nil, storage.ErrInvalid)
			return
		}

		list, err := service.Period(r.Context(), date, r.PathValue("period"))
		respond(w, list, err)
	})

	return &http.Server{Addr: addr, Handler: loggingMiddleware(mux), ReadHeaderTimeout: 5 * time.Second}
}

func save(fn func(context.Context, storage.Event) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var e storage.Event

		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		dec.DisallowUnknownFields()
		if dec.Decode(&e) != nil || !errors.Is(dec.Decode(new(any)), io.EOF) {
			respond(w, nil, storage.ErrInvalid)
			return
		}

		if id := r.PathValue("id"); id != "" {
			userID := r.URL.Query().Get("user_id")
			if userID == "" || (e.UserID != "" && e.UserID != userID) {
				respond(w, nil, storage.ErrInvalid)
				return
			}

			e.ID, e.UserID = id, userID
		}

		respond(w, nil, fn(r.Context(), e))
	}
}

func respond(w http.ResponseWriter, data any, err error) {
	switch {
	case errors.Is(err, storage.ErrInvalid):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, storage.ErrMissing):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, storage.ErrDuplicate), errors.Is(err, storage.ErrBusy):
		http.Error(w, err.Error(), http.StatusConflict)
	case err != nil:
		http.Error(w, "internal error", http.StatusInternalServerError)
	case data == nil:
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(data)
	}
}
