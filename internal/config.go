package internal

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type BasicAuth struct {
	User string `yaml:"user"`
	Hash string `yaml:"hash"`
}

type DomainEntry struct {
	Domain      string     `yaml:"domain"`
	Upstream    string     `yaml:"upstream,omitempty"`
	Body        string     `yaml:"body,omitempty"`
	RedirectWWW bool       `yaml:"redirect_www,omitempty"`
	BasicAuth   *BasicAuth `yaml:"basic_auth,omitempty"`
}

type AppConfig struct {
	Compose   string        `yaml:"compose"`
	Service   string        `yaml:"service"`
	Container string        `yaml:"container"`
	Domains   []DomainEntry `yaml:"domains"`
}

func ParseConfig(path string) (*AppConfig, error) {
	cfg, err := ReadAppConfig(path)
	if err != nil {
		return nil, err
	}
	if err := ValidateDomains(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func ReadAppConfig(path string) (*AppConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}
	var cfg AppConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}
	return &cfg, nil
}

func ValidateDomains(cfg *AppConfig) error {
	if len(cfg.Domains) == 0 {
		return fmt.Errorf("config has no domains defined")
	}
	seen := map[string]bool{}
	for _, domain := range cfg.Domains {
		if domain.Domain == "" {
			return fmt.Errorf("domain entry is missing domain")
		}
		if seen[domain.Domain] {
			return fmt.Errorf("domain %q is declared twice", domain.Domain)
		}
		seen[domain.Domain] = true
		if domain.Upstream == "" && domain.Body == "" {
			return fmt.Errorf("domain %q must define upstream or body", domain.Domain)
		}
		if domain.Upstream != "" && domain.Body != "" {
			return fmt.Errorf("domain %q cannot define both upstream and body", domain.Domain)
		}
		if domain.Body != "" && (domain.RedirectWWW || domain.BasicAuth != nil) {
			return fmt.Errorf("domain %q cannot combine body with redirect_www or basic_auth; put the directives in the body instead", domain.Domain)
		}
		if domain.RedirectWWW {
			if strings.HasPrefix(domain.Domain, "www.") {
				return fmt.Errorf("domain %q already starts with www.; redirect_www does not apply", domain.Domain)
			}
			if strings.Contains(domain.Domain, "*") {
				return fmt.Errorf("domain %q is a wildcard; redirect_www does not apply", domain.Domain)
			}
		}
		if auth := domain.BasicAuth; auth != nil {
			if auth.User == "" || auth.Hash == "" {
				return fmt.Errorf("domain %q basic_auth needs both user and hash", domain.Domain)
			}
			if !strings.HasPrefix(auth.Hash, "$2") {
				return fmt.Errorf("domain %q basic_auth hash must be a bcrypt hash; generate one with: docker compose exec caddy caddy hash-password", domain.Domain)
			}
		}
	}
	return nil
}

func WriteAppConfig(path string, cfg *AppConfig) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}
	return os.WriteFile(path, data, 0644)
}
