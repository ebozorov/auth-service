package internal

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
)

const (
	EnvDev  = "dev"
	EnvTest = "test"
	EnvProd = "prod"
)

// Config holds the static settings: they change only with a restart. They come from
// config/config.yaml, where ${VAR:-default} lets the environment override a value
// (docs/DECISION.md #25). Limits and token lifetimes are in Dynamic.
type Config struct {
	// app
	Env        string
	ConfigFile string
	Host       string
	Port       string
	PublicURL  string
	TrustProxy bool

	// log
	LogFormat string
	LogLevel  string

	// db
	DatabaseURL   string
	MigrationsDir string

	// jwt
	JWTPrivateKey string
	JWTIssuer     string

	// openapi
	OpenAPIFile string

	// web
	WebDir string

	// sign-in
	SignInRedirectURL string

	// admin
	InitialAdminEmail string
	InitialAdminName  string

	// smtp
	SMTPHost     string
	SMTPPort     string
	SMTPUsername string
	SMTPPassword string
	SMTPFrom     string
}

// LoadConfig reads the file at CONFIG_FILE (config/config.yaml by default) and applies
// the environment. All problems are reported at once.
func LoadConfig() (*Config, error) {
	path := os.Getenv("CONFIG_FILE")
	if path == "" {
		path = "config/config.yaml"
	}
	f, err := readConfigFile(path)
	if err != nil {
		return nil, err
	}
	defaulted := f.expandEnv()

	var errs []error
	boolean := func(name, value string) bool {
		b, err := strconv.ParseBool(value)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: must be true or false", name))
		}
		return b
	}

	cfg := &Config{
		Env:        f.App.Env,
		ConfigFile: path,
		Host:       f.App.Host,
		Port:       f.App.Port,
		PublicURL:  f.App.PublicURL,
		TrustProxy: boolean("app.trust_proxy (TRUST_PROXY)", f.App.TrustProxy),

		LogFormat: f.Log.Format,
		LogLevel:  f.Log.Level,

		DatabaseURL:   f.Database.URL,
		MigrationsDir: f.Database.MigrationsDir,

		JWTPrivateKey: f.JWT.PrivateKeyPath,
		JWTIssuer:     f.JWT.Issuer,

		OpenAPIFile: f.OpenAPI.File,

		WebDir: f.Web.Dir,

		SignInRedirectURL: f.SignIn.RedirectURL,

		InitialAdminEmail: f.Admin.Email,
		InitialAdminName:  f.Admin.Name,

		SMTPHost:     f.SMTP.Host,
		SMTPPort:     f.SMTP.Port,
		SMTPUsername: f.SMTP.Username,
		SMTPPassword: f.SMTP.Password,
		SMTPFrom:     f.SMTP.From,
	}

	for _, r := range []struct{ name, value string }{
		{"app.port (APP_PORT)", cfg.Port},
		{"database.url (DATABASE_URL)", cfg.DatabaseURL},
		{"database.migrations_dir (MIGRATIONS_DIR)", cfg.MigrationsDir},
		{"jwt.private_key_path (JWT_PRIVATE_KEY_PATH)", cfg.JWTPrivateKey},
		{"jwt.issuer (JWT_ISSUER)", cfg.JWTIssuer},
		{"openapi.file (OPENAPI_FILE)", cfg.OpenAPIFile},
		{"web.dir (WEB_DIR)", cfg.WebDir},
		{"sign_in.redirect_url (SIGN_IN_REDIRECT_URL)", cfg.SignInRedirectURL},
		{"smtp.from (SMTP_FROM)", cfg.SMTPFrom},
	} {
		if r.value == "" {
			errs = append(errs, fmt.Errorf("%s: required", r.name))
		}
	}

	if cfg.PublicURL == "" {
		cfg.PublicURL = cfg.BaseURL()
	}

	switch cfg.Env {
	case EnvDev, EnvTest, EnvProd:
	default:
		errs = append(errs, fmt.Errorf("app.env (APP_ENV): must be one of %s, %s, %s", EnvDev, EnvTest, EnvProd))
	}

	// Text is easier to read in a terminal; elsewhere logs go to a collector (docs/DECISION.md #26).
	if cfg.LogFormat == "" {
		cfg.LogFormat = LogFormatJSON
		if cfg.Env == EnvDev {
			cfg.LogFormat = LogFormatText
		}
	}
	if err := checkLogFormat(cfg.LogFormat); err != nil {
		errs = append(errs, fmt.Errorf("log.format (LOG_FORMAT): %w", err))
	}
	if _, err := parseLogLevel(cfg.LogLevel); err != nil {
		errs = append(errs, fmt.Errorf("log.level (LOG_LEVEL): %w", err))
	}

	// The file's defaults are for local dev. Outside dev a forgotten variable must not
	// silently create admin@localhost or send mail to Mailpit's address.
	if cfg.Env != EnvDev {
		if defaulted["INITIAL_ADMIN_EMAIL"] {
			cfg.InitialAdminEmail = ""
		}
		// Without SMTP, sign-in links are only written to the log. A link is a one-time password,
		// so this is allowed only in dev, where the log stays on the developer's machine (#13, #26).
		if cfg.SMTPHost == "" || defaulted["SMTP_HOST"] {
			errs = append(errs, fmt.Errorf("smtp.host (SMTP_HOST): required unless APP_ENV=%s", EnvDev))
		}
		if cfg.SMTPPort == "" || defaulted["SMTP_PORT"] {
			errs = append(errs, fmt.Errorf("smtp.port (SMTP_PORT): required unless APP_ENV=%s", EnvDev))
		}
	}

	if len(errs) > 0 {
		return nil, fmt.Errorf("%s: %w", path, errors.Join(errs...))
	}
	return cfg, nil
}

// ListenAddr is the address the server binds to.
func (c *Config) ListenAddr() string {
	return net.JoinHostPort(c.Host, c.Port)
}

// BaseURL is the address to open in a browser; wildcard hosts are shown as localhost.
func (c *Config) BaseURL() string {
	host := c.Host
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	return "http://" + net.JoinHostPort(host, c.Port)
}
