package issuer

import (
	"encoding/json"
	"net/http"

	"github.com/naugustin/unlinkability/pkg/crypto/bbsplus"
)

// Server is the HTTP server for the issuer service
type Server struct {
	service *Service
	mux     *http.ServeMux
}

// NewServer creates a new HTTP server for the issuer service
func NewServer(issuerKeypair *bbsplus.Keypair, issuerID string) *Server {
	service := NewService(issuerKeypair, issuerID)

	server := &Server{
		service: service,
		mux:     http.NewServeMux(),
	}

	server.registerRoutes()
	return server
}

// registerRoutes sets up all HTTP routes
func (s *Server) registerRoutes() {
	s.mux.HandleFunc("/api/v1/credentials/issue", s.handleIssueCredential)
	s.mux.HandleFunc("/api/v1/public-key", s.handleGetPublicKey)
	s.mux.HandleFunc("/health", s.handleHealth)
}

// ServeHTTP implements http.Handler
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

// handleIssueCredential handles POST /api/v1/credentials/issue
func (s *Server) handleIssueCredential(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req IssuanceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	// Validate request
	if err := ValidateCredentialRequest(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Validation failed: "+err.Error())
		return
	}

	// Issue credential
	resp, err := s.service.IssueCredential(&req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to issue credential: "+err.Error())
		return
	}

	respondJSON(w, http.StatusOK, resp)
}

// handleGetPublicKey handles GET /api/v1/public-key
func (s *Server) handleGetPublicKey(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	type PublicKeyResponse struct {
		IssuerID  string             `json:"issuer_id"`
		PublicKey *bbsplus.PublicKey `json:"public_key"`
	}

	resp := PublicKeyResponse{
		IssuerID:  s.service.GetIssuerID(),
		PublicKey: s.service.GetPublicKey(),
	}

	respondJSON(w, http.StatusOK, resp)
}

// handleHealth handles GET /health
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	type HealthResponse struct {
		Status string `json:"status"`
	}

	respondJSON(w, http.StatusOK, HealthResponse{Status: "ok"})
}

// respondJSON sends a JSON response
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// respondError sends an error response
func respondError(w http.ResponseWriter, status int, message string) {
	type ErrorResponse struct {
		Error string `json:"error"`
	}
	respondJSON(w, status, ErrorResponse{Error: message})
}
