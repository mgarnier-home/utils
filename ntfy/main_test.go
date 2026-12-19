package ntfy

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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

	if err := SendNotification("Sauvegarde réussie", "ok", "tada"); err != nil {
		t.Fatalf("SendNotification: %v", err)
	}
	if gotPath != "/backups" || gotBody != "ok" || gotTags != "tada" || gotTitle != "Sauvegarde réussie" {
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
