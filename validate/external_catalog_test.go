package templates

// Added to github.com/evumi/berth/internal/panel/templates through a go test -overlay by
// scripts/validate.sh, so the templates in this repository go through Berth's own loader and
// installer. Never written into, or committed to, Berth.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"testing/fstest"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/evumi/berth/internal/core"
	"github.com/evumi/berth/internal/panel/compose"
	"github.com/evumi/berth/internal/panel/deploy/memstore"
	"github.com/evumi/berth/internal/panel/store"
)

// fileSecrets wraps the installer's secrets with one that can also encrypt service files
// (compose top-level configs). It is set by external_configfiles_test.go, which scripts/validate.sh
// adds only for a Berth checkout that has config-file support; nil means older panels.
var fileSecrets func(compose.Encrypter) compose.Encrypter

// externalSetup is the checkout's setup plus an importer whose secrets box can store config files.
func externalSetup(t *testing.T) (*memstore.Store, string, *core.Project, *core.Environment, *Installer) {
	t.Helper()
	ms, org, p, env, in := setup(t)
	if fileSecrets != nil {
		in.Importer.Secrets = fileSecrets(in.Importer.Secrets)
	}
	return ms, org, p, env, in
}

// selectedIDs is BERTH_TEMPLATE_IDS: the templates the per-template checks are limited to.
// Empty means all. The whole catalog is always loaded.
func selectedIDs() map[string]bool {
	ids := strings.Fields(os.Getenv("BERTH_TEMPLATE_IDS"))
	if len(ids) == 0 {
		return nil
	}
	m := map[string]bool{}
	for _, id := range ids {
		m[id] = true
	}
	return m
}

// selectedCatalog is the catalog narrowed to the selected templates.
func selectedCatalog(t *testing.T) []Template {
	t.Helper()
	all := externalCatalog(t)
	sel := selectedIDs()
	if sel == nil {
		return all
	}
	var out []Template
	for _, tpl := range all {
		if sel[tpl.ID] {
			out = append(out, tpl)
		}
	}
	return out
}

func externalCatalog(t *testing.T) []Template {
	t.Helper()
	dir := os.Getenv("BERTH_TEMPLATES_DIR")
	if dir == "" {
		t.Skip("BERTH_TEMPLATES_DIR is not set")
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no templates in %s: %v", dir, err)
	}
	fsys := fstest.MapFS{}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		fsys["catalog/"+filepath.Base(f)] = &fstest.MapFile{Data: data}
	}
	all, err := load(fsys)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	builtin := map[string]bool{}
	for _, tpl := range All() {
		builtin[tpl.ID] = true
	}
	have := map[string]bool{}
	for _, tpl := range all {
		have[tpl.ID] = true
		if builtin[tpl.ID] {
			t.Errorf("%s: id is already a built-in template", tpl.ID)
		}
	}
	for id := range selectedIDs() {
		if !have[id] {
			t.Errorf("%s: no such template in %s", id, dir)
		}
	}
	return all
}

// TestExternalCatalogJSON proves the published catalog.json loads into exactly the templates
// the YAML sources do, so Berth can read it with its existing decoder and validation.
func TestExternalCatalogJSON(t *testing.T) {
	path := os.Getenv("BERTH_CATALOG_JSON")
	if path == "" {
		t.Skip("BERTH_CATALOG_JSON is not set")
	}
	want := externalCatalog(t)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Schema    int              `json:"schema"`
		Templates []map[string]any `json:"templates"`
	}
	if err := json.Unmarshal(data, &c); err != nil || c.Schema != 1 {
		t.Fatalf("catalog: schema %d: %v", c.Schema, err)
	}
	fsys := fstest.MapFS{}
	for i, entry := range c.Templates {
		doc, err := json.Marshal(entry)
		if err != nil {
			t.Fatal(err)
		}
		var tpl Template
		if err := yaml.Unmarshal(doc, &tpl); err != nil {
			t.Fatalf("entry %d: %v", i, err)
		}
		fsys["catalog/"+tpl.ID+".yaml"] = &fstest.MapFile{Data: doc}
	}
	got, err := load(fsys)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatal("catalog.json does not load into the same templates as the YAML sources")
	}
}

// skipUnlessSelected skips a template-specific test when the run names other templates.
func skipUnlessSelected(t *testing.T, id string) {
	t.Helper()
	if sel := selectedIDs(); sel != nil && !sel[id] {
		t.Skipf("%s is not selected", id)
	}
}

func externalInputs(tpl *Template) map[string]string {
	given := map[string]string{}
	for _, v := range tpl.Variables {
		if v.Required {
			given[v.Key] = "https://example.com"
			if strings.Contains(strings.ToLower(v.Key), "email") {
				given[v.Key] = "admin@example.com"
			}
			if v.Default != nil {
				given[v.Key] = *v.Default
			}
		}
	}
	return given
}

func TestExternalCatalogMetadata(t *testing.T) {
	for _, tpl := range selectedCatalog(t) {
		if tpl.Name == "" || tpl.Description.EN == "" || tpl.Description.ZH == "" || tpl.Icon == "" || tpl.Website == "" || len(tpl.Services) == 0 {
			t.Errorf("%s: incomplete metadata", tpl.ID)
		}
		for _, v := range tpl.Variables {
			if v.Description.EN == "" || v.Description.ZH == "" {
				t.Errorf("%s: variable %s has no description", tpl.ID, v.Key)
			}
		}
		if !strings.Contains(tpl.Compose, "@sha256:") {
			t.Errorf("%s: images must be pinned by digest", tpl.ID)
		}
	}
}

// Exercise the catalog's real new/existing choices, including the pool-mode guard and
// runtime name mapping; a correct-looking YAML must not overwrite isolated credentials.
func TestExternalCatalogSub2APIManagedPostgres(t *testing.T) {
	skipUnlessSelected(t, "sub2api")
	for _, tpl := range externalCatalog(t) {
		if tpl.ID != "sub2api" {
			continue
		}
		for _, mode := range []string{"new", "existing"} {
			t.Run(mode, func(t *testing.T) {
				ctx := context.Background()
				ms, org, p, env, in := externalSetup(t)
				iso := &fakeIsolator{}
				in.Databases.Isolator = iso
				choice := DatabaseChoice{Mode: mode}
				if mode == "existing" {
					pg := existingDB(t, in, org, p, "postgres")
					choice.ServiceID = pg.ID
					choices := map[string]DatabaseChoice{"DATABASE": choice, "REDIS": {Mode: "new"}}
					if _, err := in.Install(ctx, org, p.ID, "usr_x", &tpl, externalInputs(&tpl), false, choices); err == nil {
						t.Fatal("accepted existing transaction pool for Sub2API")
					}
					if len(iso.provisioned) != 0 {
						t.Fatal("pool mismatch provisioned a database")
					}
					pg.Source.DatabasePoolMode = "session"
					if err := ms.Org(org).UpdateService(ctx, pg); err != nil {
						t.Fatal(err)
					}
				}
				res, err := in.Install(ctx, org, p.ID, "usr_x", &tpl, externalInputs(&tpl), false,
					map[string]DatabaseChoice{"DATABASE": choice, "REDIS": {Mode: "new"}})
				if err != nil {
					t.Fatal(err)
				}
				if len(res.Services) != 1 || res.Services[0].Source.ComposeService != "sub2api" {
					t.Fatal("only the app should be an ordinary service")
				}
				app := res.Services[0]
				if app.Health.Path != "/health" || app.Health.StartTimeoutSecs < 360 || app.Health.IntervalSeconds > 5 {
					t.Fatal("app readiness must allow cold initialization and promptly detect a healthy API")
				}
				av := linkedVars(t, ms, org, env.ID, res, "sub2api")
				for _, key := range []string{"DATABASE_HOST", "DATABASE_PORT", "DATABASE_USER", "DATABASE_PASSWORD", "DATABASE_NAME"} {
					if av[key] == "" {
						t.Fatalf("missing deployed %s", key)
					}
				}
				if av["DATABASE_DBNAME"] != "" {
					t.Fatal("database name must be mapped from the live binding at startup")
				}
				if av["DATABASE_SSLMODE"] != "disable" || av["DATABASE_MAX_OPEN_CONNS"] != "20" || av["DATABASE_MAX_IDLE_CONNS"] != "5" {
					t.Fatal("app must use bounded connections and ordinary text parameters")
				}
				if mode == "new" {
					if len(res.Databases) != 2 || len(res.Bound) != 0 {
						t.Fatal("new install must create managed PostgreSQL and Redis")
					}
					pg := res.Databases[0]
					if pg.Source.Type != core.SourceDatabase || pg.Source.DatabaseKind != "postgres" || pg.Source.DatabasePoolMode != "session" {
						t.Fatal("new PostgreSQL must use managed session pooling")
					}
					pv, _, err := plainBox{}.Resolve(ctx, ms.Org(org), env.ID, pg.ID)
					if err != nil || av["DATABASE_PASSWORD"] != pv["POSTGRES_PASSWORD"] || av["DATABASE_NAME"] != pv["POSTGRES_DB"] || av["DATABASE_USER"] != pv["POSTGRES_USER"] {
						t.Fatal("app credentials do not match the new managed database")
					}
				} else {
					if len(res.Databases) != 1 || res.Databases[0].Source.DatabaseKind != "redis" || len(res.Bound) != 1 {
						t.Fatal("existing PostgreSQL should be bound, not recreated")
					}
					if !strings.HasPrefix(av["DATABASE_NAME"], "t_sub2api_") || av["DATABASE_USER"] != av["DATABASE_NAME"] {
						t.Fatal("existing PostgreSQL must use the isolated app database and role")
					}
					if len(iso.requiredModes) == 0 {
						t.Fatal("existing PostgreSQL was not provisioned")
					}
					for _, required := range iso.requiredModes {
						if required != "session" {
							t.Fatal("provisioning must verify deployed session pooling in every environment")
						}
					}
				}
				// Run the installed command with resolved credentials, including the DBNAME alias.
				check := "test \"$DATABASE_DBNAME\" = \"$DATABASE_NAME\" && test -n \"$DATABASE_DBNAME\""
				cmd := exec.Command("sh", "-c", strings.ReplaceAll(app.Command[2], "/app/sub2api", check))
				cmd.Env = os.Environ()
				for key, value := range av {
					cmd.Env = append(cmd.Env, key+"="+value)
				}
				if err := cmd.Run(); err != nil {
					t.Fatal("startup did not map the resolved database name")
				}
			})
		}
		return
	}
	t.Fatal("Sub2API template not found")
}

func TestExternalCatalogSub2APIStartupLifecycle(t *testing.T) {
	skipUnlessSelected(t, "sub2api")
	var command []string
	for _, tpl := range externalCatalog(t) {
		if tpl.ID != "sub2api" {
			continue
		}
		_, org, p, _, in := externalSetup(t)
		res, err := in.Install(context.Background(), org, p.ID, "usr_x", &tpl, externalInputs(&tpl), false,
			map[string]DatabaseChoice{"REDIS": {Mode: "new"}})
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range res.Services {
			if s.Source.ComposeService == "sub2api" {
				command = s.Command
			}
		}
	}
	if len(command) != 3 || command[0] != "sh" || command[1] != "-c" {
		t.Fatal("missing startup supervisor")
	}
	// Run the installed, Compose-unescaped static command against a disposable fake app.
	script := strings.ReplaceAll(command[2], "/app/sub2api", "./fake-sub2api")
	for _, tc := range []struct {
		name                     string
		failures, exit, attempts int
	}{
		{"success", 0, 0, 1}, {"migration retry", 1, 0, 2}, {"permanent failure", 9, 7, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			fake := "#!/bin/sh\nn=0\n[ ! -f attempts ] || n=$(cat attempts)\nn=$((n + 1))\nprintf '%s' \"$n\" > attempts\n[ \"$n\" -gt \"$FAILURES\" ] && exit 0\nexit 7\n"
			if err := os.WriteFile(filepath.Join(dir, "fake-sub2api"), []byte(fake), 0700); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, "sh", "-c", script)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), fmt.Sprintf("FAILURES=%d", tc.failures))
			err := cmd.Run()
			if ctx.Err() != nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != tc.exit {
				t.Fatalf("exit: %v", err)
			}
			b, err := os.ReadFile(filepath.Join(dir, "attempts"))
			if err != nil || string(b) != fmt.Sprint(tc.attempts) {
				t.Fatalf("attempts %q: %v", b, err)
			}
		})
	}
	t.Run("stop signal", func(t *testing.T) {
		dir := t.TempDir()
		fake := "#!/bin/sh\ntrap 'echo stopped > stopped; exit 0' TERM\necho ready > ready\nwhile :; do sleep 0.1; done\n"
		if err := os.WriteFile(filepath.Join(dir, "fake-sub2api"), []byte(fake), 0700); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "sh", "-c", script)
		cmd.Dir = dir
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		for {
			if _, err := os.Stat(filepath.Join(dir, "ready")); err == nil {
				break
			}
			if ctx.Err() != nil {
				_ = cmd.Wait()
				t.Fatal("child did not start")
			}
			time.Sleep(10 * time.Millisecond)
		}
		if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
			t.Fatal(err)
		}
		err := cmd.Wait()
		if ctx.Err() != nil || cmd.ProcessState.ExitCode() != 143 {
			t.Fatalf("stop exit: %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, "stopped")); err != nil {
			t.Fatal("stop signal did not reach app")
		}
	})
}

// TestExternalCatalogNewInstall dry-runs and installs every template with fresh databases.
func TestExternalCatalogNewInstall(t *testing.T) {
	ctx := context.Background()
	for _, tpl := range selectedCatalog(t) {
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
			given := externalInputs(&tpl)
			dry, err := in.Install(ctx, org, p.ID, "usr_x", &tpl, given, true, choices)
			if err != nil {
				t.Fatalf("dry run: %v", err)
			}
			for _, w := range dry.Warnings {
				t.Logf("warning: %+v", w)
			}
			res, err := in.Install(ctx, org, p.ID, "usr_x", &tpl, given, false, choices)
			if err != nil {
				t.Fatalf("install: %v", err)
			}
			if len(res.Databases) != len(tpl.Databases) || len(res.Bound) != 0 {
				t.Fatalf("databases = %d bound = %d", len(res.Databases), len(res.Bound))
			}
			for _, d := range tpl.Databases {
				v := linkedVars(t, ms, org, env.ID, res, d.LinkTo[0])
				// libSQL's credentials are its URL and token, under fixed names.
				keys := []string{d.EnvPrefix + "_HOST", d.EnvPrefix + "_PORT", d.EnvPrefix + "_PASSWORD"}
				if d.Kind == "libsql" {
					keys = []string{"LIBSQL_URL", "LIBSQL_AUTH_TOKEN"}
				}
				// A new PostgreSQL link supplies POSTGRES_URL; split fields are optional.
				if d.Kind == "postgres" {
					keys = []string{"POSTGRES_URL"}
					for _, f := range []string{"_HOST", "_PORT", "_PASSWORD"} {
						if strings.Contains(tpl.Compose, "${"+d.EnvPrefix+f) {
							keys = append(keys, d.EnvPrefix+f)
						}
					}
				}
				// A new redis gets REDIS_URL, and the split fields only where compose reads them.
				if d.Kind == "redis" {
					keys = []string{"REDIS_URL"}
					for _, f := range []string{"_HOST", "_PORT", "_PASSWORD"} {
						if strings.Contains(tpl.Compose, "${"+d.EnvPrefix+f) {
							keys = append(keys, d.EnvPrefix+f)
						}
					}
				}
				for _, k := range keys {
					if v[k] == "" {
						t.Errorf("%s: service %q (linked to the %s database) has no environment key named %s. "+
							"Berth hands a database to the app under literal <env_prefix>_ names, which is also what lets the template bind an existing database; "+
							"using ${%s} inside another variable (DB_HOST: ${%s}) does not create that key. "+
							"Fix: add `%s: ${%s}` to the environment of service %q",
							tpl.ID, d.LinkTo[0], d.EnvPrefix, k, k, k, k, k, d.LinkTo[0])
					}
				}
				if d.Kind == "redis" && strings.Contains(tpl.Compose, "${"+d.EnvPrefix+"_DB") && v[d.EnvPrefix+"_DB"] != "0" {
					t.Errorf("%s: service %q: %s_DB must be 0 for a newly created redis, got %q", tpl.ID, d.LinkTo[0], d.EnvPrefix, v[d.EnvPrefix+"_DB"])
				}
			}
			if tpl.ID == "sluice" {
				v := linkedVars(t, ms, org, env.ID, res, "sluice")
				if v["DATABASE_URL"] == "" || v["DATABASE_URL"] != v["POSTGRES_URL"] {
					t.Fatal("sluice: DATABASE_URL must be set and equal POSTGRES_URL (the managed PostgreSQL URL)")
				}
			}
			for _, s := range res.Services {
				for _, arg := range s.Command {
					if strings.Contains(arg, "$$") {
						t.Errorf("%s: service %q: the installed command still contains $$ (Compose escape not resolved), so the shell would see a literal $$: %q", tpl.ID, s.Slug, arg)
					}
				}
				t.Logf("%s command: %q", s.Slug, s.Command)
			}
		})
	}
}

// TestExternalCatalogBindExisting installs every template that can bind with each of its
// bindable databases bound to one already in the project.
func TestExternalCatalogBindExisting(t *testing.T) {
	ctx := context.Background()
	for _, tpl := range selectedCatalog(t) {
		bindable := false
		for _, d := range tpl.Databases {
			bindable = bindable || d.Bind == "existing" || d.Bind == "either"
		}
		if !bindable {
			continue
		}
		t.Run(tpl.ID, func(t *testing.T) {
			ms, org, p, env, in := externalSetup(t)
			iso := &fakeIsolator{}
			in.Databases.Isolator = iso
			choices := map[string]DatabaseChoice{}
			for _, d := range tpl.Databases {
				if d.Bind != "new" {
					db := existingDB(t, in, org, p, d.Kind)
					db.Source.DatabasePoolMode = d.PoolMode
					if err := ms.Org(org).UpdateService(ctx, db); err != nil {
						t.Fatal(err)
					}
					choices[d.EnvPrefix] = DatabaseChoice{Mode: "existing", ServiceID: db.ID}
				}
			}
			res, err := in.Install(ctx, org, p.ID, "usr_x", &tpl, externalInputs(&tpl), false, choices)
			if err != nil {
				t.Fatalf("install: %v", err)
			}
			if tpl.ID == "sluice" {
				v := linkedVars(t, ms, org, env.ID, res, "sluice")
				if v["DATABASE_URL"] == "" || v["DATABASE_URL"] != v["POSTGRES_URL"] {
					t.Fatal("sluice: DATABASE_URL must be set and equal POSTGRES_URL (the managed PostgreSQL URL)")
				}
			}
			if len(res.Bound) != len(choices) {
				t.Fatalf("bound = %+v", res.Bound)
			}
			for _, d := range tpl.Databases {
				if d.Bind == "new" {
					continue
				}
				v := linkedVars(t, ms, org, env.ID, res, d.LinkTo[0])
				keys := []string{"_HOST", "_PORT", "_PASSWORD", "_URL"}
				switch d.Kind {
				case "postgres":
					keys = append(keys, "_USER", "_NAME")
				case "redis":
					keys = append(keys, "_DB")
				}
				for _, k := range keys {
					if v[d.EnvPrefix+k] == "" {
						t.Errorf("%s: service %q bound to an existing database did not receive %s%s. "+
							"Berth injects the link values as %s_HOST, _PORT, _USER, _PASSWORD, _NAME, _URL (redis also _DB): check env_prefix and the database kind",
							tpl.ID, d.LinkTo[0], d.EnvPrefix, k, d.EnvPrefix)
					}
				}
				if d.Kind == "redis" && v[d.EnvPrefix+"_DB"] == "0" {
					t.Errorf("%s: service %q bound to an existing redis must get its own allocated %s_DB index, not 0", tpl.ID, d.LinkTo[0], d.EnvPrefix)
				}
				if d.Kind == "postgres" && !strings.HasPrefix(v[d.EnvPrefix+"_NAME"], "t_"+tpl.ID+"_") {
					t.Errorf("%s: service %q bound to an existing postgres must get an isolated database named t_%s_*, got %s_NAME=%q", tpl.ID, d.LinkTo[0], tpl.ID, d.EnvPrefix, v[d.EnvPrefix+"_NAME"])
				}
			}
		})
	}
}

// linkedVars is what the deployed service would receive: its baked compose variables and its
// database link variables, resolved like a deployment.
func linkedVars(t *testing.T, ms store.Store, org, envID string, res *Result, name string) map[string]string {
	t.Helper()
	for _, s := range res.Services {
		if s.Source.ComposeService == name || s.Slug == compose.Slugify(name) {
			v, _, err := plainBox{}.Resolve(context.Background(), ms.Org(org), envID, s.ID)
			if err != nil {
				t.Fatal(err)
			}
			return v
		}
	}
	t.Fatalf("service %s not installed", name)
	return nil
}

// TestExternalCatalogConfigFilesSupported only explains, on a Berth checkout without config-file
// support, why templates with `configs` are not checked for their files.
func TestExternalCatalogConfigFilesSupported(t *testing.T) {
	if fileSecrets != nil {
		return
	}
	for _, tpl := range selectedCatalog(t) {
		var doc struct {
			Configs map[string]any `yaml:"configs"`
		}
		if err := yaml.Unmarshal([]byte(tpl.Compose), &doc); err == nil && len(doc.Configs) > 0 {
			t.Logf("%s: has config files, not checked: this Berth checkout has no config-file support (older panel)", tpl.ID)
		}
	}
	t.Skip("this Berth checkout has no config-file support: config files are not checked")
}
