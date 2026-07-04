package internal

import (
	"strings"
	"testing"
)

func validateOne(e DomainEntry) error {
	return ValidateDomains(&AppConfig{Domains: []DomainEntry{e}})
}

func TestValidateDomainsHelpers(t *testing.T) {
	auth := &BasicAuth{User: "admin", Hash: "$2a$14$abcdefghijklmnopqrstuv"}

	valid := DomainEntry{Domain: "myapp.com", Upstream: "b:8080", RedirectWWW: true, BasicAuth: auth}
	if err := validateOne(valid); err != nil {
		t.Errorf("valid helper entry rejected: %v", err)
	}

	cases := []struct {
		name    string
		entry   DomainEntry
		wantErr string
	}{
		{
			"body with redirect_www",
			DomainEntry{Domain: "a.com", Body: "respond \"x\"", RedirectWWW: true},
			"cannot combine body",
		},
		{
			"body with basic_auth",
			DomainEntry{Domain: "a.com", Body: "respond \"x\"", BasicAuth: auth},
			"cannot combine body",
		},
		{
			"redirect_www on www domain",
			DomainEntry{Domain: "www.a.com", Upstream: "b:1", RedirectWWW: true},
			"already starts with www.",
		},
		{
			"redirect_www on wildcard",
			DomainEntry{Domain: "*.a.com", Upstream: "b:1", RedirectWWW: true},
			"wildcard",
		},
		{
			"basic_auth missing hash",
			DomainEntry{Domain: "a.com", Upstream: "b:1", BasicAuth: &BasicAuth{User: "admin"}},
			"needs both user and hash",
		},
		{
			"basic_auth plaintext password",
			DomainEntry{Domain: "a.com", Upstream: "b:1", BasicAuth: &BasicAuth{User: "admin", Hash: "hunter2"}},
			"bcrypt",
		},
	}
	for _, tc := range cases {
		err := validateOne(tc.entry)
		if err == nil {
			t.Errorf("%s: expected error", tc.name)
			continue
		}
		if !strings.Contains(err.Error(), tc.wantErr) {
			t.Errorf("%s: error %q does not contain %q", tc.name, err, tc.wantErr)
		}
	}
}

func TestCaddyfileBlockHelpers(t *testing.T) {
	got := AddBlockContent("", "myapp", []DomainEntry{{
		Domain:      "myapp.com",
		Upstream:    "myapp-backend:8080",
		RedirectWWW: true,
		BasicAuth:   &BasicAuth{User: "admin", Hash: "$2a$14$hash"},
	}})

	want := "# BEGIN caddyku:myapp\n" +
		"www.myapp.com {\n" +
		"\tredir https://myapp.com{uri} 308\n" +
		"}\n\n" +
		"myapp.com {\n" +
		"\tbasic_auth {\n" +
		"\t\tadmin $2a$14$hash\n" +
		"\t}\n" +
		"\treverse_proxy myapp-backend:8080\n" +
		"}\n\n" +
		"# END caddyku:myapp\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
