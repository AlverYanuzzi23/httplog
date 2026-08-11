package httplog

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMiddleware(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	middleware := New(logger)

	handler := middleware(func(w http.ResponseWriter, r *http.Request) error {
		w.WriteHeader(http.StatusTeapot)
		return nil
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusTeapot {
		t.Errorf("expected status %d, got %d", http.StatusTeapot, rr.Code)
	}

	var logRecord map[string]any
	if err := json.Unmarshal(buf.Bytes(), &logRecord); err != nil {
		t.Fatalf("failed to parse log: %v", err)
	}

	if logRecord["status"] != float64(http.StatusTeapot) {
		t.Errorf("expected logged status %d, got %v", http.StatusTeapot, logRecord["status"])
	}
}

func TestMiddleware_Error(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	middleware := New(logger)

	handler := middleware(func(w http.ResponseWriter, r *http.Request) error {
		return errors.New("something went wrong")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rr.Code)
	}

	var logRecord map[string]any
	if err := json.Unmarshal(buf.Bytes(), &logRecord); err != nil {
		t.Fatalf("failed to parse log: %v", err)
	}

	if logRecord["status"] != float64(http.StatusInternalServerError) {
		t.Errorf("expected logged status %d, got %v", http.StatusInternalServerError, logRecord["status"])
	}
}

func TestMiddleware_StaleStatusLogging(t *testing.T) {
	// Test Case 1: Handler writes 400 Bad Request, then returns an error.
	// Expected Logged Status: 400
	t.Run("explicit status and error", func(t *testing.T) {
		var buf bytes.Buffer
		logger := slog.New(slog.NewJSONHandler(&buf, nil))
		middleware := New(logger)

		handler := middleware(func(w http.ResponseWriter, r *http.Request) error {
			w.WriteHeader(http.StatusBadRequest)
			return errors.New("bad request error")
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
		}

		var logRecord map[string]any
		if err := json.Unmarshal(buf.Bytes(), &logRecord); err != nil {
			t.Fatalf("failed to parse log: %v", err)
		}

		if logRecord["status"] != float64(http.StatusBadRequest) {
			t.Errorf("expected logged status %d, got %v", http.StatusBadRequest, logRecord["status"])
		}
	})

	// Test Case 2: Handler writes body (implicit 200 OK), then returns an error.
	// Expected Logged Status: 200
	t.Run("implicit status and error", func(t *testing.T) {
		var buf bytes.Buffer
		logger := slog.New(slog.NewJSONHandler(&buf, nil))
		middleware := New(logger)

		handler := middleware(func(w http.ResponseWriter, r *http.Request) error {
			w.Write([]byte("hello"))
			return errors.New("post-write error")
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
		}

		var logRecord map[string]any
		if err := json.Unmarshal(buf.Bytes(), &logRecord); err != nil {
			t.Fatalf("failed to parse log: %v", err)
		}

		if logRecord["status"] != float64(http.StatusOK) {
			t.Errorf("expected logged status %d, got %v", http.StatusOK, logRecord["status"])
		}
	})

	// Test Case 3: Handler returns an error without writing anything.
	// Expected Logged Status: 500 (or configured error status)
	t.Run("no write and error", func(t *testing.T) {
		var buf bytes.Buffer
		logger := slog.New(slog.NewJSONHandler(&buf, nil))
		middleware := New(logger)

		handler := middleware(func(w http.ResponseWriter, r *http.Request) error {
			return errors.New("internal error")
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusInternalServerError {
			t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rr.Code)
		}

		var logRecord map[string]any
		if err := json.Unmarshal(buf.Bytes(), &logRecord); err != nil {
			t.Fatalf("failed to parse log: %v", err)
		}

		if logRecord["status"] != float64(http.StatusInternalServerError) {
			t.Errorf("expected logged status %d, got %v", http.StatusInternalServerError, logRecord["status"])
		}
	})
}
