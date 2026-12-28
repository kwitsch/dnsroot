// Package generator writes the Go file with the root servers.
package generator

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"go/format"
	"io"
	"net/http"
	"os"
	"regexp"
	"text/template"
	"time"

	"github.com/kwitsch/dnsroot/internal/rootfile"
)

const (
	// Version is written to the generated file. A file of another version is
	// generated again even if the root zone has not changed, so raise it
	// whenever the generated code changes.
	Version = "0.0.1"
	// OutputFile is the name of the generated file.
	OutputFile = "dnsroot.go"
)

var (
	//go:embed dnsroot.tmpl
	templateText string
	fileTemplate = template.Must(template.New(OutputFile).Parse(templateText))

	programVersionReg  = regexp.MustCompile(`(?m)^// dnsroot version:\s+(\S+)$`)
	internicVersionReg = regexp.MustCompile(`(?m)^// InterNIC version:\s+(\d+)$`)
)

// Generator generates the file OutputFile.
type Generator struct {
	Client  *http.Client
	URL     string           // address of the named.root file
	Path    string           // path of the generated file
	Package string           // package of the generated file
	Now     func() time.Time // date of the generated file
	Log     io.Writer
}

// Run downloads the root file and writes the generated file if the root zone or
// the generator has a new version. After an error the old file is unchanged.
func (g *Generator) Run(ctx context.Context) error {
	rf, err := rootfile.Get(ctx, g.Client, g.URL)
	if err != nil {
		return err
	}

	if g.isCurrent(rf) {
		fmt.Fprintln(g.Log, "No changes necessary")

		return nil
	}

	data, err := g.render(rf)
	if err != nil {
		return err
	}

	return os.WriteFile(g.Path, data, 0o644) //nolint:gosec // source code is readable for everyone
}

func (g *Generator) render(rf *rootfile.RootFile) ([]byte, error) {
	var buf bytes.Buffer

	err := fileTemplate.Execute(&buf, map[string]any{
		"package":  g.Package,
		"dversion": Version,
		"dupdate":  g.Now().Format(time.DateOnly),
		"rootfile": rf,
	})
	if err != nil {
		return nil, err
	}

	return format.Source(buf.Bytes())
}

// isCurrent reports whether the existing file was generated from the same root
// zone by the same version of the generator.
func (g *Generator) isCurrent(rf *rootfile.RootFile) bool {
	data, err := os.ReadFile(g.Path)
	if err != nil {
		return false
	}

	program := programVersionReg.FindSubmatch(data)
	internic := internicVersionReg.FindSubmatch(data)

	return program != nil && string(program[1]) == Version &&
		internic != nil && string(internic[1]) == rf.Version
}
