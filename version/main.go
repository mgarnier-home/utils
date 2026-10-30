package version

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"

	"github.com/gorilla/mux"

	"github.com/mgarnier-home/utils/buildinfo"
)

// Handler répond la version, le commit et la date de build en JSON. Il se monte aussi bien sur un
// http.ServeMux que sur un routeur gorilla/mux.
func Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(buildinfo.Get())
	}
}

func SetupVersionRoute(router *mux.Router) {
	router.Handle("/version", Handler())
}

var semverRegexp = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)$`)

type SemVer struct {
	Major int
	Minor int
	Patch int
	Raw   string // original tag value
}

func ParseSemver(s string) (SemVer, bool) {
	m := semverRegexp.FindStringSubmatch(s)
	if m == nil {
		return SemVer{}, false
	}
	major, _ := strconv.Atoi(m[1])
	minor, _ := strconv.Atoi(m[2])
	patch, _ := strconv.Atoi(m[3])
	return SemVer{Major: major, Minor: minor, Patch: patch, Raw: s}, true
}

func (a SemVer) NewerThan(b SemVer) bool {
	if a.Major != b.Major {
		return a.Major > b.Major
	}
	if a.Minor != b.Minor {
		return a.Minor > b.Minor
	}
	return a.Patch > b.Patch
}
