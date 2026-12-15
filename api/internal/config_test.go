package internal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// configKeys are every variable LoadConfig reads.
var configKeys = []string{
	"APP_ENV", "APP_HOST", "APP_PORT", "CONFIG_FILE", "PUBLIC_URL", "TRUST_PROXY",
	"LOG_FORMAT", "LOG_LEVEL",
	"DATABASE_URL", "MIGRATIONS_DIR", "JWT_PRIVATE_KEY_PATH", "JWT_ISSUER",
	"OPENAPI_FILE", "WEB_DIR", "SIGN_IN_REDIRECT_URL",
	"INITIAL_ADMIN_EMAIL", "INITIAL_ADMIN_NAME",
	"SMTP_HOST", "SMTP_PORT", "SMTP_USERNAME", "SMTP_PASSWORD", "SMTP_FROM",
}

// repoConfig is the real config file, so its defaults are tested too.
const repoConfig = "../../config/config.yaml"

// setEnv clears every config variable (empty counts as unset), then sets the given ones.
func setEnv(t *testing.T, env map[string]string) {
	t.Helper()
	for _, k := range configKeys {
		t.Setenv(k, "")
	}
	t.Setenv("CONFIG_FILE", repoConfig)
	for k, v := range env {
		t.Setenv(k, v)
	}
}

func TestLoadConfigDefaults(t *testing.T) {
	setEnv(t, nil)
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Env != EnvDev {
		t.Errorf("Env = %q, want %q", cfg.Env, EnvDev)
	}
	if cfg.PublicURL != "http://localhost:5000" {
		t.Errorf("PublicURL = %q", cfg.PublicURL)
	}
	if cfg.TrustProxy {
		t.Error("TrustProxy is on by default")
	}
	if cfg.InitialAdminEmail != "admin@localhost" {
		t.Errorf("InitialAdminEmail = %q", cfg.InitialAdminEmail)
	}
	if cfg.SMTPHost != "localhost" || cfg.SMTPPort != "1025" {
		t.Errorf("SMTP = %s:%s, want Mailpit", cfg.SMTPHost, cfg.SMTPPort)
	}
	if cfg.LogFormat != LogFormatText || cfg.LogLevel != "info" {
		t.Errorf("log %s/%s, want text/info in dev", cfg.LogFormat, cfg.LogLevel)
	}
}

func TestLoadConfigTestEnv(t *testing.T) {
	setEnv(t, map[string]string{"APP_ENV": EnvTest, "SMTP_HOST": "localhost", "SMTP_PORT": "1025"})
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.InitialAdminEmail != "" {
		t.Errorf("InitialAdminEmail = %q, want none outside dev", cfg.InitialAdminEmail)
	}
	if cfg.LogFormat != LogFormatJSON {
		t.Errorf("LogFormat = %q, want json outside dev", cfg.LogFormat)
	}
}

func TestLoadConfigProd(t *testing.T) {
	setEnv(t, map[string]string{"APP_ENV": EnvProd, "SMTP_HOST": "smtp.example.com", "SMTP_PORT": "587"})
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.InitialAdminEmail != "" {
		t.Errorf("InitialAdminEmail = %q, want none outside dev", cfg.InitialAdminEmail)
	}
}

func TestLoadConfigPublicURL(t *testing.T) {
	setEnv(t, map[string]string{"APP_HOST": "127.0.0.1", "APP_PORT": "8080"})
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.PublicURL != "http://127.0.0.1:8080" {
		t.Errorf("PublicURL = %q", cfg.PublicURL)
	}

	setEnv(t, map[string]string{"PUBLIC_URL": "https://auth.example.com"})
	cfg, err = LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.PublicURL != "https://auth.example.com" {
		t.Errorf("PublicURL = %q", cfg.PublicURL)
	}
}

func TestLoadConfigRejects(t *testing.T) {
	for name, tc := range map[string]struct {
		env  map[string]string
		want string
	}{
		"unknown env":       {map[string]string{"APP_ENV": "staging"}, "APP_ENV"},
		"bad trust proxy":   {map[string]string{"TRUST_PROXY": "yes please"}, "TRUST_PROXY"},
		"prod without smtp": {map[string]string{"APP_ENV": EnvProd}, "SMTP_HOST"},
		"test without smtp": {map[string]string{"APP_ENV": EnvTest}, "SMTP_HOST"},
		"prod without port": {map[string]string{"APP_ENV": EnvProd, "SMTP_HOST": "smtp"}, "SMTP_PORT"},
		"bad log format":    {map[string]string{"LOG_FORMAT": "yaml"}, "LOG_FORMAT"},
		"bad log level":     {map[string]string{"LOG_LEVEL": "verbose"}, "LOG_LEVEL"},
	} {
		t.Run(name, func(t *testing.T) {
			setEnv(t, tc.env)
			_, err := LoadConfig()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want an error about %s", err, tc.want)
			}
		})
	}
}

// All problems are reported at once, not one per restart.
func TestLoadConfigJoinsErrors(t *testing.T) {
	setEnv(t, map[string]string{"APP_ENV": EnvProd, "TRUST_PROXY": "x"})
	_, err := LoadConfig()
	if err == nil {
		t.Fatal("want error")
	}
	for _, key := range []string{"TRUST_PROXY", "SMTP_HOST"} {
		if !strings.Contains(err.Error(), key) {
			t.Errorf("error does not mention %s: %v", key, err)
		}
	}
}

func TestConfigAddresses(t *testing.T) {
	for _, tc := range []struct {
		host, listen, base string
	}{
		{"0.0.0.0", "0.0.0.0:5000", "http://localhost:5000"},
		{"", ":5000", "http://localhost:5000"},
		{"::", "[::]:5000", "http://localhost:5000"},
		{"127.0.0.1", "127.0.0.1:5000", "http://127.0.0.1:5000"},
		{"::1", "[::1]:5000", "http://[::1]:5000"},
	} {
		c := Config{Host: tc.host, Port: "5000"}
		if got := c.ListenAddr(); got != tc.listen {
			t.Errorf("host %q: ListenAddr = %q, want %q", tc.host, got, tc.listen)
		}
		if got := c.BaseURL(); got != tc.base {
			t.Errorf("host %q: BaseURL = %q, want %q", tc.host, got, tc.base)
		}
	}
}

// Every variable in configKeys overrides the file, and the file uses no other ones.
func TestConfigFileVariables(t *testing.T) {
	data, err := os.ReadFile(repoConfig)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"CONFIG_FILE": true} // the path of the file itself
	for _, m := range placeholder.FindAllStringSubmatch(string(data), -1) {
		if m[1] != "VAR" { // the example in the header comment
			want[m[1]] = true
		}
	}
	for _, k := range configKeys {
		if !want[k] {
			t.Errorf("%s is not in %s", k, repoConfig)
		}
		delete(want, k)
	}
	for k := range want {
		t.Errorf("%s is in %s but not in configKeys", k, repoConfig)
	}
}

// Values are put in after parsing, so YAML syntax in a password is harmless.
func TestLoadConfigEnvIsNotYAML(t *testing.T) {
	const password = `*p: "a" #b ${APP_PORT} 'c'`
	setEnv(t, map[string]string{"SMTP_PASSWORD": password})
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SMTPPassword != password {
		t.Errorf("SMTPPassword = %q, want %q", cfg.SMTPPassword, password)
	}
}

// Plain values work without a placeholder, also outside dev.
func TestLoadConfigLiteralValues(t *testing.T) {
	setEnv(t, nil)
	data, err := os.ReadFile(repoConfig)
	if err != nil {
		t.Fatal(err)
	}
	s := strings.NewReplacer(
		"${APP_ENV:-dev}", "prod", "${APP_PORT:-5000}", "8080", "${TRUST_PROXY:-false}", "true",
		"${SMTP_HOST:-localhost}", "smtp", "${SMTP_PORT:-1025}", "25",
	).Replace(string(data))
	path := filepath.Join(t.TempDir(), "config.yaml")
	writeConfig(t, path, s)
	t.Setenv("CONFIG_FILE", path)
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Env != EnvProd || cfg.Port != "8080" || !cfg.TrustProxy || cfg.SMTPHost != "smtp" || cfg.SMTPPort != "25" {
		t.Errorf("got %+v", cfg)
	}
}

func TestLoadConfigBadFile(t *testing.T) {
	setEnv(t, nil)
	path := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("CONFIG_FILE", path)
	if _, err := LoadConfig(); err == nil {
		t.Error("missing file: want error")
	}
	writeConfig(t, path, "app: {prot: 5000}\n")
	if _, err := LoadConfig(); err == nil || !strings.Contains(err.Error(), "prot") {
		t.Errorf("unknown key: got %v", err)
	}
	writeConfig(t, path, "app: {env: dev}\n")
	if _, err := LoadConfig(); err == nil || !strings.Contains(err.Error(), "database.url") {
		t.Errorf("missing value: got %v", err)
	}
}
