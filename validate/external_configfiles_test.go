package templates

// Added next to external_catalog_test.go by scripts/validate.sh only when the Berth checkout
// has config-file support (internal/core/servicefile.go). Never written into, or committed to, Berth.

import (
	"context"
	"path"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/evumi/berth/internal/core"
	"github.com/evumi/berth/internal/panel/compose"
)

// fileCapableBox keeps the installer's own secrets and adds EncryptServiceFile, which the
// in-memory test box lacks: the content stays readable as Ciphertext, like Berth's own tests.
type fileCapableBox struct{ compose.Encrypter }

func (fileCapableBox) EncryptServiceFile(_ context.Context, f *core.ServiceFile, content []byte) error {
	f.Ciphertext, f.Nonce, f.Size = append([]byte(nil), content...), []byte("n"), len(content)
	return nil
}

func init() {
	fileSecrets = func(base compose.Encrypter) compose.Encrypter { return fileCapableBox{base} }
}

// TestExternalCatalogConfigFiles installs every template that declares config files and checks
// that each target of every service ends up stored, non-empty, in the production environment.
func TestExternalCatalogConfigFiles(t *testing.T) {
	ctx := context.Background()
	for _, tpl := range selectedCatalog(t) {
		var doc struct {
			Services map[string]struct {
				Configs []any `yaml:"configs"`
			} `yaml:"services"`
			Configs map[string]any `yaml:"configs"`
		}
		if err := yaml.Unmarshal([]byte(tpl.Compose), &doc); err != nil || len(doc.Configs) == 0 {
			continue
		}
		t.Run(tpl.ID, func(t *testing.T) {
			ms, org, p, env, in := externalSetup(t)
			choices := map[string]DatabaseChoice{}
			for _, d := range tpl.Databases {
				if d.Bind == "existing" {
					t.Skip("a database must be bound to an existing one")
				}
				if d.Bind == "either" {
					choices[d.EnvPrefix] = DatabaseChoice{Mode: "new"}
				}
			}
			res, err := in.Install(ctx, org, p.ID, "usr_x", &tpl, externalInputs(&tpl), false, choices)
			if err != nil {
				t.Fatalf("install: %v", err)
			}
			for _, s := range res.Services {
				want := map[string]bool{}
				for _, c := range doc.Services[s.Source.ComposeService].Configs {
					if m, ok := c.(map[string]any); ok {
						if target, _ := m["target"].(string); target != "" {
							want[path.Clean(target)] = true
						}
					}
				}
				files, err := ms.Org(org).ServiceFiles(ctx, env.ID, s.ID)
				if err != nil {
					t.Fatal(err)
				}
				for _, f := range files {
					delete(want, f.Path)
					if len(strings.TrimSpace(string(f.Ciphertext))) == 0 {
						t.Errorf("%s: config file %s is empty", s.Slug, f.Path)
					}
				}
				for missing := range want {
					t.Errorf("%s: config file %s was not stored", s.Slug, missing)
				}
			}
		})
	}
}
