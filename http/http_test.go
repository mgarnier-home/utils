package http

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type failingYaml struct{}

func (failingYaml) MarshalYAML() (any, error) { return nil, errors.New("marshal failed") }

func TestWriteYamlResponse(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteYamlResponse(rec, map[string]int{"a": 1})

	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "a: 1" {
		t.Errorf("réponse %d %q", rec.Code, rec.Body.String())
	}
}

func TestWriteYamlResponseMarshalError(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteYamlResponse(rec, failingYaml{})

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("statut %d, attendu 500", rec.Code)
	}
}
