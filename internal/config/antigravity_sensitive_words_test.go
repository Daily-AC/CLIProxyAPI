package config

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAntigravitySensitiveWordsReplaceConfig(t *testing.T) {
	raw := []byte(`config-version: 8
oauth:
  providers:
    antigravity:
      sensitive-words-replace:
        " Old project ": "ignored"
        "Old project": " New project "
        "Remove me": ""
        " ": "ignored"
`)
	if err := ValidateV8Config(raw); err != nil {
		t.Fatalf("ValidateV8Config() error = %v", err)
	}
	cfg, err := ParseConfigBytes(raw)
	if err != nil {
		t.Fatalf("ParseConfigBytes() error = %v", err)
	}
	want := map[string]string{"Old project": " New project ", "Remove me": ""}
	if got := cfg.Antigravity.SensitiveWordsReplace; !maps.Equal(got, want) {
		t.Fatalf("Antigravity.SensitiveWordsReplace = %#v, want %#v", got, want)
	}

	cloned := cfg.CloneForRuntime()
	if got := cloned.Antigravity.SensitiveWordsReplace; !maps.Equal(got, want) {
		t.Fatalf("CloneForRuntime() replacements = %#v, want %#v", got, want)
	}
	cloned.Antigravity.SensitiveWordsReplace["Old project"] = "Updated"
	delete(cloned.Antigravity.SensitiveWordsReplace, "Remove me")
	if got := cfg.Antigravity.SensitiveWordsReplace; !maps.Equal(got, want) {
		t.Fatalf("clone mutated original replacements: %#v", got)
	}

	encoded, err := json.Marshal(cfg.Antigravity)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	var decoded AntigravityConfig
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if !maps.Equal(decoded.SensitiveWordsReplace, want) {
		t.Fatalf("JSON round trip replacements = %#v, want %#v", decoded.SensitiveWordsReplace, want)
	}
}

func TestSaveConfigPreserveComments_AntigravitySensitiveWordsReplace(t *testing.T) {
	for _, tc := range []struct {
		name        string
		initialYAML string
		v8          bool
	}{
		{name: "legacy", initialYAML: "# Keep server comment\nport: 8317\n"},
		{name: "v8", v8: true, initialYAML: `# Keep server comment
config-version: 8
server:
  port: 8317
oauth:
  providers:
    antigravity:
      sensitive-words-replace:
        " Remove me ": "stale"
        "Remove me": "original" # Keep rule comment
`},
		{name: "v8 normalized key", v8: true, initialYAML: `# Keep server comment
config-version: 8
server:
  port: 8317
oauth:
  providers:
    antigravity:
      sensitive-words-replace:
        " Remove me ": "original" # Keep rule comment
`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			configPath := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(configPath, []byte(tc.initialYAML), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg, err := LoadConfig(configPath)
			if err != nil {
				t.Fatal(err)
			}
			cfg.Antigravity.SensitiveWordsReplace = map[string]string{"Remove me": ""}
			saveAndReload := func(cfg *Config) *Config {
				t.Helper()
				if err := SaveConfigPreserveComments(configPath, cfg); err != nil {
					t.Fatal(err)
				}
				raw, err := os.ReadFile(configPath)
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(string(raw), "# Keep server comment") {
					t.Fatalf("saved YAML lost server comment:\n%s", raw)
				}
				if tc.v8 {
					if err := ValidateV8Config(raw); err != nil {
						t.Fatalf("ValidateV8Config() on saved YAML: %v", err)
					}
					if strings.Contains(string(raw), `" Remove me "`) {
						t.Fatalf("saved YAML kept stale replacement target:\n%s", raw)
					}
					if len(cfg.Antigravity.SensitiveWordsReplace) > 0 && !strings.Contains(string(raw), "# Keep rule comment") {
						t.Fatalf("saved YAML lost rule comment:\n%s", raw)
					}
				}
				reloaded, err := LoadConfig(configPath)
				if err != nil {
					t.Fatal(err)
				}
				return reloaded
			}
			reloaded := saveAndReload(cfg)
			if got := reloaded.Antigravity.SensitiveWordsReplace; !maps.Equal(got, cfg.Antigravity.SensitiveWordsReplace) {
				t.Fatalf("added empty replacement was lost: %#v", got)
			}

			const multiline = "first\n# heading"
			reloaded.Antigravity.SensitiveWordsReplace["Temporary"] = multiline
			reloaded = saveAndReload(reloaded)
			if got := reloaded.Antigravity.SensitiveWordsReplace["Temporary"]; got != multiline {
				t.Fatalf("multiline replacement = %q, want %q", got, multiline)
			}
			delete(reloaded.Antigravity.SensitiveWordsReplace, "Temporary")
			reloaded = saveAndReload(reloaded)
			if got := reloaded.Antigravity.SensitiveWordsReplace; !maps.Equal(got, cfg.Antigravity.SensitiveWordsReplace) {
				t.Fatalf("deleted replacement persisted: %#v", got)
			}

			reloaded.Antigravity.SensitiveWordsReplace = nil
			reloaded = saveAndReload(reloaded)
			if got := reloaded.Antigravity.SensitiveWordsReplace; len(got) != 0 {
				t.Fatalf("cleared replacements persisted: %#v", got)
			}
		})
	}
}
