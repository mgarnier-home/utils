package common

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func withSecret(t *testing.T, key, content string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, key), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	previous := secretsDir
	secretsDir = dir
	t.Cleanup(func() { secretsDir = previous })
}

func TestGetEnv(t *testing.T) {
	t.Setenv("TEST_STRING", "value")
	t.Setenv("TEST_INT", "42")
	t.Setenv("TEST_BOOL", "true")
	t.Setenv("TEST_BAD_INT", "4x2")

	if got := GetEnv("TEST_STRING", "default"); got != "value" {
		t.Errorf("string : %q", got)
	}
	if got := GetEnv("TEST_INT", 0); got != 42 {
		t.Errorf("int : %d", got)
	}
	if got := GetEnv("TEST_BOOL", false); !got {
		t.Error("bool : false")
	}
	if got := GetEnv("TEST_BAD_INT", 7); got != 7 {
		t.Errorf("int invalide : %d, la valeur par défaut était attendue", got)
	}
	if got := GetEnv("TEST_UNSET", "default"); got != "default" {
		t.Errorf("non définie : %q", got)
	}
}

// Les fichiers de secrets Docker se terminent presque toujours par un retour à la ligne.
func TestGetEnvSecretFileTrailingNewline(t *testing.T) {
	withSecret(t, "test_port", "8080\n")

	if got := GetEnv("TEST_PORT", 1); got != 8080 {
		t.Errorf("GetEnv : %d, attendu 8080", got)
	}
	if err, got := GetEnvValue("TEST_PORT", 1, true); err != nil || got != 8080 {
		t.Errorf("GetEnvValue : %d, %v ; attendu 8080", got, err)
	}
	if err, got := GetEnvValue("TEST_PORT", "", true); err != nil || got != "8080" {
		t.Errorf("GetEnvValue string : %q, %v ; attendu \"8080\"", got, err)
	}
}

func TestGetEnvValue(t *testing.T) {
	t.Setenv("TEST_LIST", "a,b,c")
	t.Setenv("TEST_BAD_BOOL", "maybe")

	if err, got := GetEnvValue("TEST_LIST", []string{}, false); err != nil || !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Errorf("liste : %v, %v", got, err)
	}
	if err, _ := GetEnvValue("TEST_UNSET", "", true); err == nil {
		t.Error("une variable requise absente doit renvoyer une erreur")
	}
	if err, got := GetEnvValue("TEST_UNSET", "default", false); err != nil || got != "default" {
		t.Errorf("non requise absente : %q, %v", got, err)
	}
	if err, got := GetEnvValue("TEST_BAD_BOOL", true, false); err == nil || got != true {
		t.Errorf("bool invalide : %v, %v ; erreur et valeur par défaut attendues", got, err)
	}
}
