package generator_test

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kwitsch/dnsroot/internal/generator"
)

const (
	fixture = "../rootfile/testdata/named.root"
	golden  = "testdata/dnsroot.go.golden"
)

func read(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

func write(t *testing.T, path, content string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// newGenerator returns a generator for a server that answers with the content.
func newGenerator(t *testing.T, content string) (gen *generator.Generator, log *bytes.Buffer) {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(content))
	}))
	t.Cleanup(srv.Close)

	log = &bytes.Buffer{}

	return &generator.Generator{
		Client:  srv.Client(),
		URL:     srv.URL,
		Path:    filepath.Join(t.TempDir(), generator.OutputFile),
		Package: "example",
		Now:     func() time.Time { return time.Date(2026, time.December, 28, 12, 0, 0, 0, time.UTC) },
		Log:     log,
	}, log
}

func TestRunWritesFile(t *testing.T) {
	t.Parallel()

	gen, _ := newGenerator(t, read(t, fixture))
	if err := gen.Run(t.Context()); err != nil {
		t.Fatal(err)
	}

	if got, want := read(t, gen.Path), read(t, golden); got != want {
		t.Errorf("generated file:\n%s\nwant:\n%s", got, want)
	}
}

func TestRunQuotesValues(t *testing.T) {
	t.Parallel()

	const operator = `A & B "C" \ <D>`

	gen, _ := newGenerator(t, strings.Replace(read(t, fixture), "VERISIGN, INC.", operator, 1))
	if err := gen.Run(t.Context()); err != nil {
		t.Fatal(err)
	}

	file, err := parser.ParseFile(token.NewFileSet(), gen.Path, nil, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}

	if !ast.IsGenerated(file) {
		t.Error("the file is not marked as generated")
	}

	if want := `"A & B \"C\" \\ <D>"`; !strings.Contains(read(t, gen.Path), want) {
		t.Errorf("the file does not contain %s", want)
	}
}

func TestRunUpdatesOnlyWhenNecessary(t *testing.T) {
	t.Parallel()

	current := read(t, golden)
	tests := map[string]struct {
		existing string
		updated  bool
	}{
		"current":                {current + "// marker\n", false},
		"other root zone":        {strings.Replace(current, "2026122201", "2024032501", 1), true},
		"other program version":  {strings.Replace(current, generator.Version, "0.0.0", 1), true},
		"version with 2 digits":  {strings.Replace(current, generator.Version, "0.10.0", 1), true},
		"file without a version": {"package example\n", true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			gen, log := newGenerator(t, read(t, fixture))
			write(t, gen.Path, tt.existing)

			if err := gen.Run(t.Context()); err != nil {
				t.Fatal(err)
			}

			want := tt.existing
			if tt.updated {
				want = current
			}

			if got := read(t, gen.Path); got != want {
				t.Errorf("file:\n%s\nwant:\n%s", got, want)
			}

			if unchanged := strings.Contains(log.String(), "No changes necessary"); unchanged == tt.updated {
				t.Errorf("log = %q", log)
			}
		})
	}
}

func TestRunKeepsFileOnError(t *testing.T) {
	t.Parallel()

	const existing = "package example\n"

	tests := map[string]struct {
		content, pkg string
	}{
		"unusable download": {"<html>Maintenance</html>", "example"},
		"invalid package":   {read(t, fixture), "not a package"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			gen, _ := newGenerator(t, tt.content)
			gen.Package = tt.pkg
			write(t, gen.Path, existing)

			if err := gen.Run(t.Context()); err == nil {
				t.Error("Run() succeeded")
			}

			if got := read(t, gen.Path); got != existing {
				t.Errorf("the file was changed:\n%s", got)
			}
		})
	}
}
