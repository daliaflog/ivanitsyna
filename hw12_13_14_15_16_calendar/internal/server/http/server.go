package internalhttp

import (
	"net/http"
	"time"

	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/app"
)

// New создаёт HTTP-сервер календаря.
func New(addr string, _ app.App) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("Hello, world!")) })

	return &http.Server{Addr: addr, Handler: loggingMiddleware(mux), ReadHeaderTimeout: 5 * time.Second}
}
