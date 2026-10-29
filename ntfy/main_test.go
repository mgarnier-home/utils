package ntfy

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNotificationTitleUsesParisTime(t *testing.T) {
	cases := map[string]time.Time{
		"Backup - 15/07/2026 14:00:00": time.Date(2026, 7, 15, 12, 0, 0, 0, time.UTC), // heure d'été, UTC+2
		"Backup - 15/01/2026 13:00:00": time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC), // heure d'hiver, UTC+1
	}
	for want, at := range cases {
		if got := notificationTitle("Backup", at); got != want {
			t.Errorf("titre %q, attendu %q", got, want)
		}
	}
}

func TestSendNotification(t *testing.T) {
	var gotPath, gotBody, gotTitle, gotTags string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		gotPath, gotBody = r.URL.Path, string(body)
		gotTitle, gotTags = r.Header.Get("Title"), r.Header.Get("Tags")
	}))
	defer server.Close()

	t.Setenv("NTFY_SERVER", strings.TrimPrefix(server.URL, "http://")+"/")
	t.Setenv("NTFY_TOPIC", "/backups")

	if err := SendNotification("Autosaver", "ok", "tada"); err != nil {
		t.Fatalf("SendNotification: %v", err)
	}
	if gotPath != "/backups" || gotBody != "ok" || gotTags != "tada" || !strings.HasPrefix(gotTitle, "Autosaver - ") {
		t.Errorf("requête reçue : chemin %q, corps %q, titre %q, tags %q", gotPath, gotBody, gotTitle, gotTags)
	}
}

func TestSendNotificationErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()

	t.Setenv("NTFY_SERVER", strings.TrimPrefix(server.URL, "http://"))
	t.Setenv("NTFY_TOPIC", "backups")
	if err := SendNotification("t", "m", ""); err == nil {
		t.Error("une réponse 403 doit renvoyer une erreur")
	}

	t.Setenv("NTFY_TOPIC", "")
	if err := SendNotification("t", "m", ""); err == nil {
		t.Error("une configuration incomplète doit renvoyer une erreur")
	}
}
