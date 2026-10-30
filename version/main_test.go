package version

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"

	"github.com/mgarnier-home/utils/buildinfo"
)

func TestParseSemver(t *testing.T) {
	cases := map[string]bool{
		"1.2.3": true, "v1.2.3": true, "v10.20.30": true,
		"1.2": false, "v1.2.3-rc1": false, "1.2.3.4": false, "latest": false, "": false,
	}
	for input, valid := range cases {
		got, ok := ParseSemver(input)
		if ok != valid {
			t.Errorf("ParseSemver(%q) valide=%v, attendu %v", input, ok, valid)
		}
		if ok && got.Raw != input {
			t.Errorf("ParseSemver(%q).Raw = %q", input, got.Raw)
		}
	}

	if got, _ := ParseSemver("v1.20.3"); got.Major != 1 || got.Minor != 20 || got.Patch != 3 {
		t.Errorf("ParseSemver(v1.20.3) = %+v", got)
	}
}

func TestNewerThan(t *testing.T) {
	cases := []struct {
		a, b  string
		newer bool
	}{
		{"1.10.0", "1.9.9", true}, // comparaison numérique, pas alphabétique
		{"2.0.0", "1.99.99", true},
		{"1.2.4", "1.2.3", true},
		{"1.2.3", "1.2.3", false},
		{"1.2.3", "1.3.0", false},
	}
	for _, c := range cases {
		a, _ := ParseSemver(c.a)
		b, _ := ParseSemver(c.b)
		if got := a.NewerThan(b); got != c.newer {
			t.Errorf("%s.NewerThan(%s) = %v, attendu %v", c.a, c.b, got, c.newer)
		}
	}
}

func TestVersionRoute(t *testing.T) {
	old := buildinfo.Version
	buildinfo.Version = "1.4.0"
	defer func() { buildinfo.Version = old }()

	router := mux.NewRouter()
	SetupVersionRoute(router)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/version", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("statut %d, attendu 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type %q, attendu application/json", ct)
	}
	var got buildinfo.Info
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("JSON invalide %q : %v", rec.Body.String(), err)
	}
	if got != buildinfo.Get() || got.Version != "1.4.0" {
		t.Fatalf("corps %+v, attendu %+v", got, buildinfo.Get())
	}
}
