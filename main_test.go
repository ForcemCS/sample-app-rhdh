package main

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

// TestPersonLifecycle exercises the full routing stack end-to-end over a real
// HTTP server, mirroring the ordered create/read/update/delete integration test
// from the original Spring Boot project (PersonControllerTests).
func TestPersonLifecycle(t *testing.T) {
	repo := repository.NewInMemoryPersonRepository()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := httptest.NewServer(newRouter(repo, logger))
	defer srv.Close()
	client := srv.Client()

	// create
	created := postJSON(t, client, srv.URL+"/api", domain.Person{
		FirstName: "John", LastName: "Doe", Email: "john@example.com",
		PhoneNumber: "123456789", DateOfBirth: "1990-01-01", Gender: "M",
		Address: "Test Street 1",
	})
	if created.ID != 1 {
		t.Fatalf("created id = %d, want 1", created.ID)
	}

	// read all
	all := getJSON[[]domain.Person](t, client, srv.URL+"/api")
	if len(all) != 1 {
		t.Fatalf("findAll len = %d, want 1", len(all))
	}

	// read by id
	one := getJSON[domain.Person](t, client, srv.URL+"/api/1")
	if one.ID != 1 || one.FirstName != "John" {
		t.Fatalf("findById = %+v, want id=1 John", one)
	}

	// update
	one.FirstName = "Updated"
	one.LastName = "Person"
	if code := putJSON(t, client, srv.URL+"/api", one); code != http.StatusOK {
		t.Fatalf("update status = %d, want %d", code, http.StatusOK)
	}
	updated := getJSON[domain.Person](t, client, srv.URL+"/api/1")
	if updated.FirstName != "Updated" || updated.LastName != "Person" {
		t.Fatalf("after update = %+v, want Updated Person", updated)
	}

	// delete
	if code := deleteReq(t, client, srv.URL+"/api/1"); code != http.StatusOK {
		t.Fatalf("delete status = %d, want %d", code, http.StatusOK)
	}
	if code := statusOf(t, client, srv.URL+"/api/1"); code != http.StatusNotFound {
		t.Fatalf("after delete status = %d, want %d", code, http.StatusNotFound)
	}
}

func TestHealthEndpoint(t *testing.T) {
	repo := repository.NewInMemoryPersonRepository()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := httptest.NewServer(newRouter(repo, logger))
	defer srv.Close()

	body := getJSON[map[string]string](t, srv.Client(), srv.URL+"/actuator/health")
	if body["status"] != "UP" {
		t.Fatalf("health status = %q, want UP", body["status"])
	}
}

func postJSON(t *testing.T, c *http.Client, url string, body domain.Person) domain.Person {
	t.Helper()
	payload, _ := json.Marshal(body)
	resp, err := c.Post(url, "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("post status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	var out domain.Person
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode post response: %v", err)
	}
	return out
}

func getJSON[T any](t *testing.T, c *http.Client, url string) T {
	t.Helper()
	resp, err := c.Get(url)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get %s status = %d, want %d", url, resp.StatusCode, http.StatusOK)
	}
	var out T
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode get response: %v", err)
	}
	return out
}

func putJSON(t *testing.T, c *http.Client, url string, body domain.Person) int {
	t.Helper()
	payload, _ := json.Marshal(body)
	req, _ := http.NewRequest(http.MethodPut, url, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

func deleteReq(t *testing.T, c *http.Client, url string) int {
	t.Helper()
	req, _ := http.NewRequest(http.MethodDelete, url, nil)
	resp, err := c.Do(req)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

func statusOf(t *testing.T, c *http.Client, url string) int {
	t.Helper()
	resp, err := c.Get(url)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer func() { _, _ = io.Copy(io.Discard, resp.Body); resp.Body.Close() }()
	return resp.StatusCode
}
