package content

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "maps.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

const okMap = `{"id":1,"name":"A","width":100,"height":100,"spawn":{"x":1,"y":1},"zones":1,"capacity":5}`

func TestLoadRepoData(t *testing.T) {
	defs, err := LoadMaps("../../../../data")
	if err != nil || len(defs) == 0 {
		t.Fatalf("repo data invalid: %v", err)
	}
}

func TestLoadErrors(t *testing.T) {
	cases := map[string]string{
		"missing":   "",
		"syntax":    `{`,
		"empty":     `{"maps":[]}`,
		"invalid":   `{"maps":[{"id":0}]}`,
		"duplicate": `{"maps":[` + okMap + `,` + okMap + `]}`,
	}
	for name, body := range cases {
		dir := t.TempDir()
		if body != "" {
			dir = write(t, body)
		}
		if _, err := LoadMaps(dir); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
	defs, err := LoadMaps(write(t, `{"maps":[`+okMap+`]}`))
	if err != nil || len(defs) != 1 || !strings.EqualFold(defs[0].Name, "a") {
		t.Errorf("valid file: %v %v", defs, err)
	}
}
