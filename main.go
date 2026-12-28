// Command dnsroot generates a Go file with the names and addresses of the DNS
// root servers. It is meant to be used with go generate.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/kwitsch/dnsroot/internal/generator"
	"github.com/kwitsch/dnsroot/internal/rootfile"
)

//go:generate go run .

// downloadTimeout limits the download of the root file.
const downloadTimeout = 30 * time.Second

func main() {
	pkg := os.Getenv("GOPACKAGE")
	if pkg == "" {
		fmt.Fprintln(os.Stderr, "GOPACKAGE is missing in environment")
		fmt.Fprintln(os.Stderr, "This application is intended to be used with go generate")
		os.Exit(1)
	}

	gen := generator.Generator{
		Client:  &http.Client{Timeout: downloadTimeout},
		URL:     rootfile.URL,
		Path:    generator.OutputFile,
		Package: pkg,
		Now:     time.Now,
		Log:     os.Stdout,
	}
	if err := gen.Run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
