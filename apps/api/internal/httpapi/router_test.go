package httpapi

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHealthAndReadiness(t *testing.T) {
	gin.SetMode(gin.TestMode)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	for _, tc := range []struct {
		path string
		ping func(context.Context) error
		code int
		body string
	}{
		{"/health", func(context.Context) error { return errors.New("offline") }, http.StatusOK, `"status":"ok"`},
		{"/ready", func(context.Context) error { return nil }, http.StatusOK, `"status":"ok"`},
		{"/ready", func(context.Context) error { return errors.New("offline") }, http.StatusServiceUnavailable, `"code":"DATABASE_UNAVAILABLE"`},
		{"/missing", func(context.Context) error { return nil }, http.StatusNotFound, `"code":"NOT_FOUND"`},
	} {
		recorder := httptest.NewRecorder()
		NewRouter(tc.ping, log).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if recorder.Code != tc.code || !strings.Contains(recorder.Body.String(), tc.body) {
			t.Errorf("%s: got %d %s", tc.path, recorder.Code, recorder.Body.String())
		}
	}
}

func TestPanicResponseDoesNotExposeDetails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := NewRouter(func(context.Context) error { return nil }, slog.New(slog.NewTextHandler(io.Discard, nil)))
	r.GET("/panic", func(*gin.Context) { panic("private detail") })
	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/panic", nil))
	if recorder.Code != http.StatusInternalServerError || strings.Contains(recorder.Body.String(), "private detail") {
		t.Fatalf("unexpected panic response: %d %s", recorder.Code, recorder.Body.String())
	}
}
