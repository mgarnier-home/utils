package os

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecOsCommandStreamKeepsAllOutput(t *testing.T) {
	var out bytes.Buffer

	// La commande se termine juste après sa dernière ligne : c'est là que la sortie se perd si
	// Wait ferme les tubes avant que les lecteurs aient fini.
	err := ExecOsCommandStream(&OsCommand{
		OsCommand:     "sh",
		OsCommandArgs: []string{"-c", "seq 1 5000; echo err-line >&2"},
	}, &out, "test")
	if err != nil {
		t.Fatalf("ExecOsCommandStream: %v", err)
	}

	got := out.String()
	if n := strings.Count(got, "\n"); n != 5001 {
		t.Errorf("%d lignes reçues, 5001 attendues", n)
	}
	for _, want := range []string{"test - 1\n", "test - 5000\n", "test - err-line\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("ligne %q absente", want)
		}
	}
}

func TestExecOsCommandOutputReportsFailure(t *testing.T) {
	_, err := ExecOsCommandOutput(&OsCommand{OsCommand: "sh", OsCommandArgs: []string{"-c", "echo boom; exit 3"}})
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("erreur contenant la sortie de la commande attendue, obtenu %v", err)
	}
}

func TestFileExists(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	for path, want := range map[string]bool{file: true, dir: false, filepath.Join(dir, "absent"): false} {
		got, err := FileExists(path)
		if err != nil || got != want {
			t.Errorf("FileExists(%s) = %v, %v ; attendu %v", path, got, err, want)
		}
	}
}
