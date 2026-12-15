package internal

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"regexp"

	"gopkg.in/yaml.v3"
)

// configFile mirrors config/config.yaml. Static values are strings, because each may be
// a ${VAR:-default} placeholder; LoadConfig expands and checks them.
type configFile struct {
	App struct {
		Env        string `yaml:"env"`
		Host       string `yaml:"host"`
		Port       string `yaml:"port"`
		PublicURL  string `yaml:"public_url"`
		TrustProxy string `yaml:"trust_proxy"`
	} `yaml:"app"`
	Log struct {
		Format string `yaml:"format"`
		Level  string `yaml:"level"`
	} `yaml:"log"`
	Database struct {
		URL           string `yaml:"url"`
		MigrationsDir string `yaml:"migrations_dir"`
	} `yaml:"database"`
	JWT struct {
		PrivateKeyPath string `yaml:"private_key_path"`
		Issuer         string `yaml:"issuer"`
	} `yaml:"jwt"`
	OpenAPI struct {
		File string `yaml:"file"`
	} `yaml:"openapi"`
	Web struct {
		Dir string `yaml:"dir"`
	} `yaml:"web"`
	SignIn struct {
		RedirectURL string `yaml:"redirect_url"`
	} `yaml:"sign_in"`
	Admin struct {
		Email string `yaml:"email"`
		Name  string `yaml:"name"`
	} `yaml:"admin"`
	SMTP struct {
		Host     string `yaml:"host"`
		Port     string `yaml:"port"`
		Username string `yaml:"username"`
		Password string `yaml:"password"`
		From     string `yaml:"from"`
	} `yaml:"smtp"`
	Dynamic Dynamic `yaml:"dynamic"`
}

// readConfigFile parses the file without expanding placeholders. Missing dynamic keys
// get their defaults.
func readConfigFile(path string) (*configFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	f := &configFile{Dynamic: DefaultDynamic()}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true) // a typo in a key name is an error, not a silent default
	if err := dec.Decode(f); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return f, nil
}

var placeholder = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)(?::-([^}]*))?\}`)

// expandEnv replaces ${VAR} and ${VAR:-default} in every static value. An empty variable
// counts as unset. It works on parsed values, not on the YAML text, so a password may
// contain any character. The result holds the variables whose default was used.
func (f *configFile) expandEnv() (defaulted map[string]bool) {
	defaulted = map[string]bool{}
	expand := func(s string) string {
		return placeholder.ReplaceAllStringFunc(s, func(m string) string {
			p := placeholder.FindStringSubmatch(m)
			if v := os.Getenv(p[1]); v != "" {
				return v
			}
			defaulted[p[1]] = true
			return p[2]
		})
	}
	sections := reflect.ValueOf(f).Elem()
	for i := range sections.NumField() {
		section := sections.Field(i)
		for j := range section.NumField() {
			if v := section.Field(j); v.Kind() == reflect.String {
				v.SetString(expand(v.String()))
			}
		}
	}
	return defaulted
}
