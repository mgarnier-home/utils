package logger

import (
	"strings"
	"testing"
)

// Une bibliothèque qui journalise (http.GetRequest, par exemple) ne doit pas faire planter
// l'application qui n'a pas appelé InitAppLogger.
func TestPackageFunctionsWorkWithoutInit(t *testing.T) {
	buffer := captureLogOutput(t)

	Infof("sans init %d", 1)

	if output := buffer.String(); !strings.Contains(output, "sans init 1") {
		t.Errorf("expected output to contain %q, got %q", "sans init 1", output)
	}
}
