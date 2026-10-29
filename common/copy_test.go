package common

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// failingFile échoue sur chaque écriture, comme une connexion SFTP coupée ou un disque plein.
type failingFile struct {
	*os.File
}

var errWrite = errors.New("write failed")

func (f failingFile) WriteAt([]byte, int64) (int, error) { return 0, errWrite }

func writeSource(t *testing.T, size int) (string, []byte) {
	t.Helper()
	data := make([]byte, size)
	for i := range data {
		data[i] = byte(i * 7)
	}
	path := filepath.Join(t.TempDir(), "src")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path, data
}

func openFile(s string) (ReadWriterAt, error) { return os.Open(s) }

func TestParallelCopyFileWriteError(t *testing.T) {
	src, _ := writeSource(t, 100_000)
	dst := filepath.Join(t.TempDir(), "dst")

	err := ParallelCopyFile(src, dst, openFile, func(s string) (ReadWriterAt, error) {
		f, err := os.Create(s)
		return failingFile{f}, err
	}, nil)
	if !errors.Is(err, errWrite) {
		t.Fatalf("erreur d'écriture attendue, obtenu %v", err)
	}
}
