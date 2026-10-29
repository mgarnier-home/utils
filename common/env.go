package common

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// secretsDir est le dossier des secrets Docker ; variable pour pouvoir le remplacer dans les tests.
var secretsDir = "/run/secrets"

func InitEnvFromFile() {
	envFilePath := GetEnv("ENV_FILE_PATH", "./.env")

	ex, err := os.Executable()
	if err != nil {
		panic(err)
	}

	exPath := path.Dir(ex)

	if !path.IsAbs(envFilePath) {
		envFilePath = path.Join(exPath, envFilePath)
	}

	godotenv.Overload(envFilePath)
}

// lookupEnv lit la variable d'environnement, sinon le secret Docker du même nom en minuscules.
func lookupEnv(key string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	content, err := os.ReadFile(filepath.Join(secretsDir, strings.ToLower(key)))
	if err != nil {
		return ""
	}

	// Les fichiers de secrets se terminent en général par un retour à la ligne.
	return strings.TrimRight(string(content), "\r\n")
}

func GetEnv[T bool | string | int](key string, defaultValue T) T {
	value := lookupEnv(key)

	if value == "" {
		return defaultValue
	}

	switch any(defaultValue).(type) {
	case bool:
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return any(boolValue).(T)
		}
	case int:
		if intValue, err := strconv.Atoi(value); err == nil {
			return any(intValue).(T)
		}
	case string:
		return any(value).(T)
	}
	return defaultValue
}

func GetEnvValue[T bool | string | int | []string](key string, defaultValue T, required bool) (error, T) {
	value := lookupEnv(key)

	if value == "" {
		if required {
			return fmt.Errorf("Required environment variable %s is not set", key), defaultValue
		}
		return nil, defaultValue
	}

	switch any(defaultValue).(type) {
	case bool:
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return nil, any(boolValue).(T)
		}
	case int:
		if intValue, err := strconv.Atoi(value); err == nil {
			return nil, any(intValue).(T)
		}
	case string:
		return nil, any(value).(T)
	case []string:
		return nil, any(strings.Split(value, ",")).(T)
	}

	return fmt.Errorf("Environment variable %s has an invalid type", key), defaultValue
}
