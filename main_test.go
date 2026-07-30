package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGreet(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	greet(w, r)

	resp := w.Result()
	body := w.Body.String()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	if !strings.HasPrefix(body, "Hello World!") {
		t.Errorf("expected body to start with 'Hello World!', got %s", body)
	}
}

func TestGreetHandler(t *testing.T) {
	handler := http.HandlerFunc(greet)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	handler.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	body := w.Body.String()
	if !strings.HasPrefix(body, "Hello World!") {
		t.Errorf("expected body to start with 'Hello World!', got %s", body)
	}
}
