package http

import (
	"crypto/subtle"
	"crypto/tls"
	"fmt"
	"net/http"

	"github.com/mgarnier-home/utils/logger"
	"gopkg.in/yaml.v3"
)

func LogRequestMiddleware(logger *logger.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			logger.Infof("%s \"%s\" Request", r.Method, r.URL.Path)

			next.ServeHTTP(w, r)
		})
	}
}

func CorsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "*") // Replace * with specific origin(s) if needed
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Api-Token, Authorization")

		// Handle preflight request
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func CheckApiTokenMiddleware(authorizedToken string, header string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			apiToken := r.Header.Get(header)

			// Jeton non configuré : refus. Comparaison en temps constant pour ne pas révéler le jeton.
			if authorizedToken == "" || subtle.ConstantTimeCompare([]byte(apiToken), []byte(authorizedToken)) != 1 {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			} else {
				next.ServeHTTP(w, r)
			}
		})
	}
}

func GetRequest(url string) error {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // WARNING: disables all certificate checks!
	}
	client := &http.Client{
		Transport: transport,
	}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to get %s: %s", url, resp.Status)
	}
	logger.Infof("Successfully got %s", url)
	return nil
}

func WriteYamlResponse(w http.ResponseWriter, data interface{}) {
	// w.Header().Set("Content-Type", "application/x-yaml")
	bytes, err := yaml.Marshal(data)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		logger.Errorf("Error marshalling data to YAML: %v", err)
		return
	}

	// Le statut part avec le premier octet : on ne l'envoie qu'une fois la réponse prête.
	w.WriteHeader(http.StatusOK)

	if _, err = w.Write(bytes); err != nil {
		logger.Errorf("Error writing response: %v", err)
	}
}

func WriteTextResponse(w http.ResponseWriter, data string) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)

	// Le statut est déjà envoyé : une erreur d'écriture ne peut plus que se journaliser.
	if _, err := w.Write([]byte(data)); err != nil {
		logger.Errorf("Error writing response: %v", err)
	}
}
