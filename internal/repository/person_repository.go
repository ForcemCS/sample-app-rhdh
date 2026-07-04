// Package repository provides persistence for domain models.
package repository

import (
	"sort"
	"sync"

	"github.com/piomin/sample-app-rhdh/internal/domain"
)

// PersonRepository defines the persistence operations for Person. It mirrors the
// subset of Spring Data's CrudRepository that the original application relied on,
// which keeps the handler layer unaware of the concrete storage backend.
type PersonRepository interface {
	FindAll() []domain.Person
	FindByID(id int64) (domain.Person, bool)
	Save(p domain.Person) domain.Person
	DeleteByID(id int64)
}

// InMemoryPersonRepository is a concurrency-safe, in-memory implementation that
// replaces the H2 database used by the Java version. Identifiers are
// auto-incremented, matching JPA's GenerationType.IDENTITY.
type InMemoryPersonRepository struct {
	mu     sync.RWMutex
	data   map[int64]domain.Person
	nextID int64
}

// NewInMemoryPersonRepository returns an empty repository ready for use.
func NewInMemoryPersonRepository() *InMemoryPersonRepository {
	return &InMemoryPersonRepository{
		data:   make(map[int64]domain.Person),
		nextID: 1,
	}
}

// FindAll returns every stored person ordered by ascending id.
func (r *InMemoryPersonRepository) FindAll() []domain.Person {
	r.mu.RLock()
	defer r.mu.RUnlock()

	people := make([]domain.Person, 0, len(r.data))
	for _, p := range r.data {
		people = append(people, p)
	}
	sort.Slice(people, func(i, j int) bool { return people[i].ID < people[j].ID })
	return people
}

// FindByID returns the person with the given id and whether it was found.
func (r *InMemoryPersonRepository) FindByID(id int64) (domain.Person, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.data[id]
	return p, ok
}

// Save inserts a new person when its ID is zero (assigning a fresh identity) or
// updates the existing record otherwise, mirroring CrudRepository.save.
func (r *InMemoryPersonRepository) Save(p domain.Person) domain.Person {
	r.mu.Lock()
	defer r.mu.Unlock()

	if p.ID == 0 {
		p.ID = r.nextID
		r.nextID++
	} else if p.ID >= r.nextID {
		r.nextID = p.ID + 1
	}
	r.data[p.ID] = p
	return p
}

// DeleteByID removes the person with the given id. Deleting a missing id is a
// no-op, matching CrudRepository.deleteById.
func (r *InMemoryPersonRepository) DeleteByID(id int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.data, id)
}
