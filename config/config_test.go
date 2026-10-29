package config

import (
	"reflect"
	"strings"
	"testing"
)

type testConfig struct {
	Name     string   `key:"TEST_CFG_NAME" required:"true"`
	Mode     string   `key:"TEST_CFG_MODE" default-value:"local"`
	Port     int      `key:"TEST_CFG_PORT" default-value:"3000"`
	Debug    bool     `key:"TEST_CFG_DEBUG" default-value:"false"`
	Hosts    []string `key:"TEST_CFG_HOSTS" default-value:"a,b"`
	Ignored  string
	Required int `key:"TEST_CFG_REQUIRED_INT" required:"true"`
}

func loadTestConfig(t *testing.T) (*testConfig, []error) {
	t.Helper()
	t.Setenv("ENV_FILE_PATH", t.TempDir()+"/absent.env")
	cfg := &testConfig{}
	return cfg, GetConfig(cfg)
}

func TestGetConfig(t *testing.T) {
	t.Setenv("TEST_CFG_NAME", "orchestrator")
	t.Setenv("TEST_CFG_PORT", "8080")
	t.Setenv("TEST_CFG_DEBUG", "true")
	t.Setenv("TEST_CFG_REQUIRED_INT", "5")

	cfg, errs := loadTestConfig(t)
	if len(errs) > 0 {
		t.Fatalf("erreurs inattendues : %v", errs)
	}

	want := testConfig{Name: "orchestrator", Mode: "local", Port: 8080, Debug: true, Hosts: []string{"a", "b"}, Required: 5}
	if !reflect.DeepEqual(*cfg, want) {
		t.Errorf("config %+v, attendu %+v", *cfg, want)
	}
}

func TestGetConfigMissingRequired(t *testing.T) {
	_, errs := loadTestConfig(t)

	joined := ""
	for _, err := range errs {
		joined += err.Error() + "\n"
	}
	for _, key := range []string{"TEST_CFG_NAME", "TEST_CFG_REQUIRED_INT"} {
		if !strings.Contains(joined, key) {
			t.Errorf("erreur attendue pour %s, obtenu : %s", key, joined)
		}
	}
}

func TestGetConfigSliceWithoutDefaultIsEmpty(t *testing.T) {
	type sliceConfig struct {
		Labels []string `key:"TEST_CFG_LABELS"`
	}
	t.Setenv("ENV_FILE_PATH", t.TempDir()+"/absent.env")

	cfg := &sliceConfig{}
	if errs := GetConfig(cfg); len(errs) > 0 {
		t.Fatalf("erreurs inattendues : %v", errs)
	}
	if len(cfg.Labels) != 0 {
		t.Errorf("liste vide attendue, obtenu %q", cfg.Labels)
	}
}
