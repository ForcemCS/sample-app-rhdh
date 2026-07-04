// Package domain holds the core business models exposed by the service.
package domain

// Person is the central domain model served by the REST API. The field set and
// JSON names intentionally match the original Spring Boot entity so existing
// clients keep working (camelCase names, numeric id).
type Person struct {
	ID          int64  `json:"id"`
	FirstName   string `json:"firstName"`
	LastName    string `json:"lastName"`
	Email       string `json:"email"`
	PhoneNumber string `json:"phoneNumber"`
	DateOfBirth string `json:"dateOfBirth"` // ISO-8601 calendar date, e.g. "1990-01-01"
	Gender      string `json:"gender"`
	Address     string `json:"address"`
}
