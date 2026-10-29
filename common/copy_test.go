package common

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// failingFile échoue sur chaque écriture, comme une connexion SFTP coupée ou un disque plein.
type failingFile struct {
	*os.File
}

var errWrite = errors.New("write failed")

func (f failingFile) WriteAt([]byte, int64) (int, error) { return 0, errWrite }

// shortFile annonce une taille plus grande que son contenu, comme un fichier tronqué pendant la copie.
type shortFile struct {
	*os.File
}

type bigInfo struct{ os.FileInfo }

func (bigInfo) Size() int64 { return 1 << 20 }

func (f shortFile) Stat() (os.FileInfo, error) {
	info, err := f.File.Stat()
	return bigInfo{info}, err
}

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

func openFile(s string) (ReadWriterAt, error)   { return os.Open(s) }
func createFile(s string) (ReadWriterAt, error) { return os.Create(s) }

func TestParallelCopyFile(t *testing.T) {
	// Taille non multiple du nombre de morceaux ni du tampon, pour couvrir le dernier morceau partiel.
	src, data := writeSource(t, 1<<20+12345)
	dst := filepath.Join(t.TempDir(), "dst")

	var lastTotal, lastSize int64
	err := ParallelCopyFile(src, dst, openFile, createFile, func(_ int, total, size int64) {
		lastTotal, lastSize = total, size
	})
	if err != nil {
		t.Fatalf("ParallelCopyFile: %v", err)
	}

	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, data) {
		t.Fatal("la copie diffère de la source")
	}
	if lastTotal != int64(len(data)) || lastSize != int64(len(data)) {
		t.Errorf("progression finale %d/%d, attendu %d/%d", lastTotal, lastSize, len(data), len(data))
	}
}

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

func TestParallelCopyFileShortSource(t *testing.T) {
	src, _ := writeSource(t, 1000)
	dst := filepath.Join(t.TempDir(), "dst")

	done := make(chan error, 1)
	go func() {
		done <- ParallelCopyFile(src, dst, func(s string) (ReadWriterAt, error) {
			f, err := os.Open(s)
			return shortFile{f}, err
		}, createFile, nil)
	}()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("erreur attendue pour une source plus courte que sa taille annoncée")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("la copie ne se termine pas sur une source tronquée")
	}
}

func TestCopyWithProgress(t *testing.T) {
	data := bytes.Repeat([]byte("x"), 100_000)
	var dst bytes.Buffer
	var calls int
	var lastTotal int64

	n, err := CopyWithProgress(&dst, bytes.NewReader(data), func(_ int, total int64) {
		calls++
		lastTotal = total
	})
	if err != nil || n != int64(len(data)) || !bytes.Equal(dst.Bytes(), data) {
		t.Fatalf("copie : %d octets, %v", n, err)
	}
	if calls < 2 || lastTotal != int64(len(data)) {
		t.Errorf("progression : %d appels, total final %d", calls, lastTotal)
	}
}

type errWriter struct{}

func (errWriter) Write([]byte) (int, error) { return 0, errWrite }

// autosaver compte sur cette erreur pour ne pas annoncer comme réussie une archive tronquée.
func TestCopyWithProgressReturnsWriteError(t *testing.T) {
	for name, progress := range map[string]func(int, int64){"avec progression": func(int, int64) {}, "sans progression": nil} {
		if _, err := CopyWithProgress(errWriter{}, bytes.NewReader([]byte("data")), progress); !errors.Is(err, errWrite) {
			t.Errorf("%s : erreur d'écriture attendue, obtenu %v", name, err)
		}
	}
}
