// Command build compiles templates/*.yaml into one content-addressed catalog file.
//
//	go run ./cmd/build -o dist
//
// writes dist/catalog.json and dist/catalog.sha256. Each catalog entry is its YAML document
// converted to JSON with the same keys, so Berth decodes it with the yaml.v3 decoder and
// validation it already uses for the embedded catalog (JSON is YAML). The file holds no
// timestamp, so the same templates always produce the same bytes and digest.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"

	"gopkg.in/yaml.v3"
)

// Schema is the catalog format version; Berth refuses a schema it does not know.
const Schema = 1

var idRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,40}$`)

type catalog struct {
	Schema    int              `json:"schema"`
	Templates []map[string]any `json:"templates"`
}

func main() {
	src := flag.String("templates", "templates", "directory of <id>.yaml templates")
	out := flag.String("o", "dist", "output directory")
	flag.Parse()
	if err := build(*src, *out); err != nil {
		fmt.Fprintln(os.Stderr, "build:", err)
		os.Exit(1)
	}
}

func build(src, out string) error {
	files, err := filepath.Glob(filepath.Join(src, "*.yaml"))
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no templates in %s", src)
	}
	sort.Strings(files)
	c := catalog{Schema: Schema}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		var doc map[string]any
		dec := yaml.NewDecoder(bytes.NewReader(data))
		if err := dec.Decode(&doc); err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		id, _ := doc["id"].(string)
		if !idRe.MatchString(id) || filepath.Base(f) != id+".yaml" {
			return fmt.Errorf("%s: id %q must be valid and match the file name", f, id)
		}
		if _, ok := doc["compose"].(string); !ok && doc["kind"] != "git" {
			return fmt.Errorf("%s: a compose template needs a compose string", f)
		}
		c.Templates = append(c.Templates, doc)
	}
	body, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, '\n')
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	sum := sha256.Sum256(body)
	if err := os.WriteFile(filepath.Join(out, "catalog.json"), body, 0o644); err != nil {
		return err
	}
	digest := hex.EncodeToString(sum[:])
	if err := os.WriteFile(filepath.Join(out, "catalog.sha256"), []byte(digest+"\n"), 0o644); err != nil {
		return err
	}
	fmt.Printf("%d templates, sha256 %s\n", len(c.Templates), digest)
	return nil
}
