// Command sample-app-rhdh is a small Person CRUD REST service. It is a Go port
// of the original Spring Boot demo used to showcase continuous development with
// Claude Code on GitHub.
package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/piomin/sample-app-rhdh/internal/handler"
	"github.com/piomin/sample-app-rhdh/internal/repository"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	repo := repository.NewInMemoryPersonRepository()
	mux := newRouter(repo, logger)

	addr := ":" + port()
	logger.Info("Starting sample-app-rhdh", "addr", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// newRouter builds the application's HTTP router. It is separated from main so
// tests can exercise the full routing stack without binding a real socket.
func newRouter(repo repository.PersonRepository, logger *slog.Logger) *http.ServeMux {
	mux := http.NewServeMux()
	handler.NewPersonHandler(repo, logger).Register(mux)
	handler.RegisterActuator(mux)
	return mux
}

// port returns the TCP port to listen on, honouring $PORT and defaulting to the
// Spring Boot convention of 8080.
func port() string {
	if p := os.Getenv("PORT"); p != "" {
		return p
	}
	return "8080"
}
