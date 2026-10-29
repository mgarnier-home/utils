package ntfy

import (
	"bytes"
	"crypto/tls"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/mgarnier-home/utils/common"
)

func SendNotification(title, message, tags string) error {
	ntfyTopic := common.GetEnv("NTFY_TOPIC", "")
	ntfyServer := common.GetEnv("NTFY_SERVER", "")

	if ntfyTopic == "" || ntfyServer == "" {
		return errors.New("invalid ntfy configuration")
	}

	ntfyServer = strings.TrimSuffix(ntfyServer, "/")
	ntfyTopic = strings.TrimPrefix(ntfyTopic, "/")

	ntfyUrl := fmt.Sprintf("http://%s/%s", ntfyServer, ntfyTopic)

	req, err := http.NewRequest("POST", ntfyUrl, bytes.NewBufferString(message))
	if err != nil {
		return err
	}

	req.Header.Set("Title", notificationTitle(title, time.Now()))
	req.Header.Set("Tags", tags)

	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
			},
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error while sending a NTFY notification, url: %s, error: %w, ", ntfyUrl, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("error while sending a NTFY notification, url: %s, status code: %d, ", ntfyUrl, resp.StatusCode)
	}
	return nil
}

// Base de fuseaux embarquée (time/tzdata) : le chargement ne peut pas échouer, même sur une image sans tzdata.
var parisLocation, _ = time.LoadLocation("Europe/Paris")

func notificationTitle(title string, at time.Time) string {
	return fmt.Sprintf("%s - %s", title, at.In(parisLocation).Format("02/01/2006 15:04:05"))
}
