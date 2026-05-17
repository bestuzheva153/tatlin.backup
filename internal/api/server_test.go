package api

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tatlin.backup/internal/dns"
)

type fakeManager struct {
	servers []string
	err     error
}

func (m *fakeManager) List() ([]string, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.servers, nil
}

func (m *fakeManager) Add(address string) error {
	if m.err != nil {
		return m.err
	}
	m.servers = append(m.servers, address)
	return nil
}

func (m *fakeManager) Delete(address string) error {
	if m.err != nil {
		return m.err
	}
	return nil
}

func TestHandleList(t *testing.T) {
	handler := NewServer(&fakeManager{servers: []string{"8.8.8.8"}}, slog.Default()).Routes()
	request := httptest.NewRequest(http.MethodGet, "/dns", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status mismatch: got %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Body.String(), `"8.8.8.8"`) {
		t.Fatalf("response does not contain dns server: %s", response.Body.String())
	}
}

func TestHandleAddRejectsInvalidJSON(t *testing.T) {
	handler := NewServer(&fakeManager{}, slog.Default()).Routes()
	request := httptest.NewRequest(http.MethodPost, "/dns", bytes.NewBufferString(`{"address":`))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status mismatch: got %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestHandleAddRejectsOversizedJSON(t *testing.T) {
	server := NewServer(&fakeManager{}, slog.Default())
	server.SetMaxBodyBytes(16)
	handler := server.Routes()
	request := httptest.NewRequest(http.MethodPost, "/dns", bytes.NewBufferString(`{"address":"8.8.8.8"}`))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status mismatch: got %d, want %d", response.Code, http.StatusRequestEntityTooLarge)
	}
}

func TestHandleAddRejectsUnknownFields(t *testing.T) {
	handler := NewServer(&fakeManager{}, slog.Default()).Routes()
	request := httptest.NewRequest(http.MethodPost, "/dns", bytes.NewBufferString(`{"address":"8.8.8.8","extra":true}`))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status mismatch: got %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestHandleAddRejectsWrongContentType(t *testing.T) {
	handler := NewServer(&fakeManager{}, slog.Default()).Routes()
	request := httptest.NewRequest(http.MethodPost, "/dns", bytes.NewBufferString(`{"address":"8.8.8.8"}`))
	request.Header.Set("Content-Type", "text/plain")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("status mismatch: got %d, want %d", response.Code, http.StatusUnsupportedMediaType)
	}
}

func TestHandleAddMapsManagerErrors(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
	}{
		{name: "invalid address", err: dns.ErrInvalidAddress, status: http.StatusBadRequest},
		{name: "already exists", err: dns.ErrAlreadyExists, status: http.StatusConflict},
		{name: "unexpected error", err: errors.New("disk failed"), status: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewServer(&fakeManager{err: tt.err}, slog.Default()).Routes()
			request := httptest.NewRequest(http.MethodPost, "/dns", bytes.NewBufferString(`{"address":"8.8.8.8"}`))
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != tt.status {
				t.Fatalf("status mismatch: got %d, want %d", response.Code, tt.status)
			}
		})
	}
}
