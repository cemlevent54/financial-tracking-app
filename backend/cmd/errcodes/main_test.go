package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"finans-app-backend/internal/apperr"
)

// Frontend'deki üretilmiş dosya backend kataloğundan geri kalırsa test düşer:
// yeni kod eklendiyse `make errcodes` çalıştır.
func TestFrontendCatalogUpToDate(t *testing.T) {
	path := filepath.FromSlash(filepath.Join("..", "..", defaultOut))
	got, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		t.Skip("frontend not checked out")
	}
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bytes.ReplaceAll(got, []byte("\r\n"), []byte("\n")), generate()) {
		t.Fatalf("%s is stale; run `make errcodes`", path)
	}
}

var codePattern = regexp.MustCompile(`^[a-z]+\.[a-z0-9_]+$`)
var placeholder = regexp.MustCompile(`\{(\w+)\}`)

func TestCatalogEntries(t *testing.T) {
	for _, d := range apperr.Catalog() {
		if !codePattern.MatchString(d.Code) {
			t.Errorf("%s: code must look like <module>.<reason>", d.Code)
		}
		if d.Status < 400 || d.Status > 599 {
			t.Errorf("%s: status %d is not an error status", d.Code, d.Status)
		}
		if d.EN == "" || d.TR == "" {
			t.Errorf("%s: both en and tr texts are required", d.Code)
		}
		// tr ve en aynı ayrıntı anahtarlarını kullanmalı; yoksa bir dilde {x} çiğ kalır.
		en, tr := placeholder.FindAllString(d.EN, -1), placeholder.FindAllString(d.TR, -1)
		if len(en) != len(tr) {
			t.Errorf("%s: placeholders differ: en=%v tr=%v", d.Code, en, tr)
		}
	}
}

// Kaynakta .Field("x") ile kullanılan her alanın apperr.Fields'ta etiketi olmalı;
// yoksa arayüzde çiğ alan adı (ör. "due_date") görünür.
func TestFieldErrorsHaveLabels(t *testing.T) {
	use := regexp.MustCompile(`\.Field\("(\w+)"\)`)
	root := filepath.Join("..", "..", "internal")
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".go" || strings.HasSuffix(p, "_test.go") {
			return err
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, m := range use.FindAllSubmatch(src, -1) {
			if _, ok := apperr.Fields[string(m[1])]; !ok {
				t.Errorf("%s: field %q has no label in apperr.Fields", p, m[1])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
