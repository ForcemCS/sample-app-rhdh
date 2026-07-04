package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/piomin/sample-app-rhdh/internal/domain"
	"github.com/piomin/sample-app-rhdh/internal/repository"
)

// newTestMux builds the Person API backed by a fresh in-memory repository. It is
// the Go equivalent of the @WebMvcTest slice used in the original project, minus
// the mocking framework: the real (but ephemeral) repository is fast enough that
// mocking adds no value.
func newTestMux() (*http.ServeMux, *repository.InMemoryPersonRepository) {
	repo := repository.NewInMemoryPersonRepository()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	mux := http.NewServeMux()
	NewPersonHandler(repo, logger).Register(mux)
	return mux, repo
}

func samplePerson(firstName, lastName string) domain.Person {
	return domain.Person{
		FirstName:   firstName,
		LastName:    lastName,
		Email:       firstName + "@example.com",
		PhoneNumber: "123456789",
		DateOfBirth: "1990-01-01",
		Gender:      "M",
		Address:     "Test Street 1",
	}
}

func doRequest(t *testing.T, mux http.Handler, method, target string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(payload)
	}
	req := httptest.NewRequest(method, target, reader)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestShouldReturnAllPersons(t *testing.T) {
	mux, repo := newTestMux()
	repo.Save(samplePerson("John", "Doe"))
	repo.Save(samplePerson("Jane", "Doe"))

	rec := doRequest(t, mux, http.MethodGet, "/api", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var people []domain.Person
	if err := json.Unmarshal(rec.Body.Bytes(), &people); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(people) != 2 {
		t.Fatalf("len = %d, want 2", len(people))
	}
	if people[0].ID != 1 || people[0].FirstName != "John" {
		t.Errorf("people[0] = %+v, want id=1 firstName=John", people[0])
	}
	if people[1].ID != 2 {
		t.Errorf("people[1].ID = %d, want 2", people[1].ID)
	}
}

func TestShouldReturnPersonByID(t *testing.T) {
	mux, repo := newTestMux()
	repo.Save(samplePerson("John", "Doe"))

	rec := doRequest(t, mux, http.MethodGet, "/api/1", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var p domain.Person
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if p.ID != 1 || p.FirstName != "John" || p.LastName != "Doe" {
		t.Errorf("person = %+v, want id=1 John Doe", p)
	}
}

func TestShouldReturnNotFoundWhenPersonMissing(t *testing.T) {
	mux, _ := newTestMux()

	rec := doRequest(t, mux, http.MethodGet, "/api/999", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestShouldAddPerson(t *testing.T) {
	mux, repo := newTestMux()

	rec := doRequest(t, mux, http.MethodPost, "/api", samplePerson("John", "Doe"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var saved domain.Person
	if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if saved.ID != 1 || saved.FirstName != "John" {
		t.Errorf("saved = %+v, want id=1 firstName=John", saved)
	}
	if _, ok := repo.FindByID(1); !ok {
		t.Error("person was not persisted")
	}
}

func TestAddIgnoresClientSuppliedID(t *testing.T) {
	mux, _ := newTestMux()

	request := samplePerson("John", "Doe")
	request.ID = 999 // must be ignored, mirroring obj.setId(null)

	rec := doRequest(t, mux, http.MethodPost, "/api", request)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var saved domain.Person
	if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if saved.ID != 1 {
		t.Errorf("saved.ID = %d, want 1 (client id must be ignored)", saved.ID)
	}
}

func TestShouldUpdatePerson(t *testing.T) {
	mux, repo := newTestMux()
	repo.Save(samplePerson("John", "Doe"))

	update := samplePerson("John", "Updated")
	update.ID = 1
	rec := doRequest(t, mux, http.MethodPut, "/api", update)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	stored, ok := repo.FindByID(1)
	if !ok {
		t.Fatal("person disappeared after update")
	}
	if stored.LastName != "Updated" {
		t.Errorf("lastName = %q, want Updated", stored.LastName)
	}
}

func TestShouldDeletePerson(t *testing.T) {
	mux, repo := newTestMux()
	repo.Save(samplePerson("John", "Doe"))

	rec := doRequest(t, mux, http.MethodDelete, "/api/1", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if _, ok := repo.FindByID(1); ok {
		t.Error("person was not deleted")
	}
}
