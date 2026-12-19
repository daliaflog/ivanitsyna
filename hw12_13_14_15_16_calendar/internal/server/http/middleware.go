package internalhttp

import (
	"log/slog"
	"net/http"
	"time"
)

type response struct {
	http.ResponseWriter
	code int
}

// WriteHeader запоминает код ответа для журнала и отправляет его клиенту.
func (w *response) WriteHeader(code int) { w.code = code; w.ResponseWriter.WriteHeader(code) }

// loggingMiddleware записывает в журнал сведения о запросе и ответе сервера.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		out := &response{w, http.StatusOK}
		next.ServeHTTP(out, r)
		slog.Info("request", "client", r.RemoteAddr, "start", start, "method", r.Method, "uri", r.RequestURI,
			"protocol", r.Proto, "code", out.code, "latency", time.Since(start), "agent", r.UserAgent())
	})
}
