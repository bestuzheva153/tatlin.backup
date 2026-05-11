package api

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"tatlin.backup/internal/dns"
)

type DNSManager interface {
	List() ([]string, error)
	Add(address string) error
	Delete(address string) error
}

type Server struct {
	manager DNSManager
	logger  *slog.Logger
}

type dnsRequest struct {
	Address string `json:"address"`
}

type dnsResponse struct {
	Servers []string `json:"servers,omitempty"`
	Error   string   `json:"error,omitempty"`
}

func NewServer(manager DNSManager, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{manager: manager, logger: logger}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /dns", s.handleList)
	mux.HandleFunc("POST /dns", s.handleAdd)
	mux.HandleFunc("DELETE /dns", s.handleDelete)
	return s.recoverMiddleware(s.loggingMiddleware(mux))
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	servers, err := s.manager.List()
	if err != nil {
		s.logger.Error("list dns servers failed", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to list dns servers")
		return
	}
	writeJSON(w, http.StatusOK, dnsResponse{Servers: servers})
}

func (s *Server) handleAdd(w http.ResponseWriter, r *http.Request) {
	var req dnsRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	if err := s.manager.Add(req.Address); err != nil {
		s.writeManagerError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"status": "created"})
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	var req dnsRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	if err := s.manager.Delete(req.Address); err != nil {
		s.writeManagerError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (s *Server) writeManagerError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, dns.ErrInvalidAddress):
		writeError(w, http.StatusBadRequest, "invalid dns server address")
	case errors.Is(err, dns.ErrAlreadyExists):
		writeError(w, http.StatusConflict, "dns server already exists")
	case errors.Is(err, dns.ErrNotFound):
		writeError(w, http.StatusNotFound, "dns server not found")
	default:
		s.logger.Error("dns manager operation failed", "error", err)
		writeError(w, http.StatusInternalServerError, "dns manager operation failed")
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json request body")
		return false
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid json request body")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, dnsResponse{Error: message})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		s.logger.Info("request handled",
			"method", r.Method,
			"path", r.URL.Path,
			"status", recorder.status,
			"duration", time.Since(started).String(),
			"remote", r.RemoteAddr,
		)
	})
}

func (s *Server) recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				s.logger.Error("panic recovered", "panic", recovered, "method", r.Method, "path", r.URL.Path)
				writeError(w, http.StatusInternalServerError, "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
