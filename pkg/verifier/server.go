package verifier

import (
	"encoding/json"
	"net/http"
	"time"
)

// Server handles HTTP requests for the verifier service
type Server struct {
	service *Service
	mux     *http.ServeMux
}

// NewServer creates a new HTTP server for the verifier service
func NewServer(verifierID string, challengeTimeout time.Duration) *Server {
	service := NewService(verifierID, challengeTimeout)
	server := &Server{
		service: service,
		mux:     http.NewServeMux(),
	}
	server.registerRoutes()
	return server
}

// ServeHTTP implements http.Handler
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("/api/v1/presentations/challenge", s.handleCreateChallenge)
	s.mux.HandleFunc("/api/v1/presentations/verify", s.handleVerifyPresentation)
	s.mux.HandleFunc("/api/v1/verifier-id", s.handleGetVerifierID)
	s.mux.HandleFunc("/health", s.handleHealth)
}

// handleCreateChallenge creates a new challenge for presentation
func (s *Server) handleCreateChallenge(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req PresentationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	resp, err := s.service.CreateChallenge(&req)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, resp)
}

// handleVerifyPresentation verifies a presentation
func (s *Server) handleVerifyPresentation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req VerificationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	resp, err := s.service.VerifyPresentation(&req)
	if err != nil && err != ErrInvalidChallenge {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Return 200 even if verification failed - the response contains the details
	respondJSON(w, http.StatusOK, resp)
}

// handleGetVerifierID returns the verifier's ID
func (s *Server) handleGetVerifierID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{
		"verifier_id": s.service.GetVerifierID(),
	})
}

// handleHealth handles health check requests
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

// respondJSON writes a JSON response
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// respondError writes an error response
func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{
		"error": message,
	})
}
