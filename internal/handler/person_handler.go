// Package handler exposes the HTTP layer of the service.
package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/piomin/sample-app-rhdh/internal/domain"
	"github.com/piomin/sample-app-rhdh/internal/repository"
)

// PersonHandler serves the Person REST API, mirroring the endpoints of the
// original Spring Boot PersonController mounted under /api.
type PersonHandler struct {
	repo repository.PersonRepository
	log  *slog.Logger
}

// NewPersonHandler wires a handler to its repository and logger.
func NewPersonHandler(repo repository.PersonRepository, log *slog.Logger) *PersonHandler {
	return &PersonHandler{repo: repo, log: log}
}

// Register mounts the Person endpoints onto mux. It relies on Go 1.22+
// method-aware routing patterns, keeping the handler dependency-free.
func (h *PersonHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api", h.findAll)
	mux.HandleFunc("GET /api/{id}", h.findByID)
	mux.HandleFunc("POST /api", h.add)
	mux.HandleFunc("PUT /api", h.update)
	mux.HandleFunc("DELETE /api/{id}", h.delete)
}

func (h *PersonHandler) findAll(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.repo.FindAll())
}

func (h *PersonHandler) findByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	person, ok := h.repo.FindByID(id)
	if !ok {
		// The Java version threw and returned 500 here; 404 is the correct
		// REST semantics for a missing resource.
		http.Error(w, "person not found", http.StatusNotFound)
		return
	}
	h.log.Info("Found", "id", person.ID)
	writeJSON(w, http.StatusOK, person)
}

func (h *PersonHandler) add(w http.ResponseWriter, r *http.Request) {
	var person domain.Person
	if err := json.NewDecoder(r.Body).Decode(&person); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	person.ID = 0 // ignore any client-supplied id, mirroring obj.setId(null)
	saved := h.repo.Save(person)
	h.log.Info("Added", "person", saved)
	writeJSON(w, http.StatusOK, saved)
}

func (h *PersonHandler) update(w http.ResponseWriter, r *http.Request) {
	var person domain.Person
	if err := json.NewDecoder(r.Body).Decode(&person); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	h.repo.Save(person)
	h.log.Info("Updated", "id", person.ID)
	w.WriteHeader(http.StatusOK)
}

func (h *PersonHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	h.repo.DeleteByID(id)
	h.log.Info("Removed", "id", id)
	w.WriteHeader(http.StatusOK)
}

func parseID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
