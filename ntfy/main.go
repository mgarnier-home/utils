package ntfy

import (
	"bytes"
	"crypto/tls"
	"errors"
	"fmt"
	"net/http"
	"strings"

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

	req.Header.Set("Title", title)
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
