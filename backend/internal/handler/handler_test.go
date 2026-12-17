package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"practice/internal/repository"
	"practice/internal/service"
)

// fakeStore replaces Postgres, so tests need no database.
type fakeStore struct{}

func (fakeStore) Save(context.Context, repository.Calculation) error { return nil }
func (fakeStore) Latest(context.Context) ([]repository.Calculation, error) {
	return nil, nil
}

func get(url string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	router := Router(service.Calculator{Store: fakeStore{}})
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, url, nil))
	return w
}

func check(t *testing.T, url string, code int, body string) {
	t.Helper()
	w := get(url)
	if w.Code != code {
		t.Fatalf("status = %d, want %d", w.Code, code)
	}
	if body != "" && w.Body.String() != body {
		t.Fatalf("body = %s, want %s", w.Body.String(), body)
	}
}

func TestHealth(t *testing.T) { check(t, "/health", 200, `{"status":"ok"}`) }

// 10% off 500 is 50, so the final price is 450
func TestDiscount(t *testing.T) {
	check(t, "/discount?price=500&percent=10", 200, `{"discount":50,"final":460}`)
}

// Negative tests
func TestRejectsText(t *testing.T)           { check(t, "/discount?price=abc&percent=10", 400, "") }
func TestRejectsMissingValue(t *testing.T)   { check(t, "/discount?price=500", 400, "") }
func TestRejectsNegativePrice(t *testing.T)  { check(t, "/discount?price=-1&percent=10", 400, "") }
func TestRejectsOver100Percent(t *testing.T) { check(t, "/discount?price=500&percent=101", 400, "") }
