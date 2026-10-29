package common

import (
	"encoding/hex"
	"testing"
	"time"
)

func TestGenerateRandomString(t *testing.T) {
	for size := 0; size <= 21; size++ {
		got, err := GenerateRandomString(size)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != size {
			t.Errorf("GenerateRandomString(%d) : longueur %d", size, len(got))
		}
		if _, err := hex.DecodeString(got + got); err != nil {
			t.Errorf("GenerateRandomString(%d) = %q : pas de l'hexadécimal", size, got)
		}
	}

	a, _ := GenerateRandomString(20)
	b, _ := GenerateRandomString(20)
	if a == b {
		t.Error("deux appels ont donné la même chaîne")
	}
}

func TestGetDateOfDay(t *testing.T) {
	if got, want := GetDateOfDay(), time.Now().Format("2006-01-02"); got != want {
		t.Errorf("GetDateOfDay() = %q, attendu %q", got, want)
	}
}
