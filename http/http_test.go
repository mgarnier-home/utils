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

func TestCheckApiTokenMiddleware(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })

	cases := []struct {
		name, configured, sent string
		want                   int
	}{
		{"bon jeton", "secret", "secret", http.StatusNoContent},
		{"mauvais jeton", "secret", "nope", http.StatusUnauthorized},
		{"jeton absent", "secret", "", http.StatusUnauthorized},
		// Un jeton non configuré ne doit pas ouvrir l'API à tout le monde.
		{"jeton configuré vide", "", "", http.StatusUnauthorized},
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		if c.sent != "" {
			req.Header.Set("Api-Token", c.sent)
		}
		rec := httptest.NewRecorder()
		CheckApiTokenMiddleware(c.configured, "Api-Token")(ok).ServeHTTP(rec, req)

		if rec.Code != c.want {
			t.Errorf("%s : statut %d, attendu %d", c.name, rec.Code, c.want)
		}
	}
}
