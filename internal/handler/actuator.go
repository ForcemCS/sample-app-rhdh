package handler

import "net/http"

// RegisterActuator exposes a minimal health endpoint compatible with the Spring
// Boot Actuator contract used by the original application:
// GET /actuator/health -> {"status":"UP"}.
func RegisterActuator(mux *http.ServeMux) {
	mux.HandleFunc("GET /actuator/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "UP"})
	})
}
