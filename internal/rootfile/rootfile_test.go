package rootfile_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/kwitsch/dnsroot/internal/rootfile"
)

const fixture = "testdata/named.root"

func readFixture(t *testing.T) string {
	t.Helper()

	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

// before returns the part of the text in front of the separator.
func before(text, separator string) string {
	head, _, _ := strings.Cut(text, separator)

	return head
}

func want() *rootfile.RootFile {
	return &rootfile.RootFile{
		Version:    "2026122201",
		LastUpdate: "2026-12-22",
		Servers: []rootfile.RootServer{
			{
				Name:     "A.ROOT-SERVERS.NET",
				Formerly: "NS.INTERNIC.NET",
				A:        "198.41.0.4",
				AAAA:     "2001:503:ba3e::2:30",
			},
			{
				Name:       "J.ROOT-SERVERS.NET",
				OperatedBy: "VERISIGN, INC.",
				A:          "192.58.128.30",
				AAAA:       "2001:503:c27::2:30",
			},
		},
	}
}

func TestParse(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		old, replacement string
		change           func(*rootfile.RootFile)
	}{
		"fixture": {"", "", func(*rootfile.RootFile) {}},
		"day with one digit": {"December 22, 2026", "January 2, 2026", func(rf *rootfile.RootFile) {
			rf.LastUpdate = "2026-01-02"
		}},
		"operator with special characters": {"VERISIGN, INC.", "A-B & C/D (\"E\")", func(rf *rootfile.RootFile) {
			rf.Servers[1].OperatedBy = "A-B & C/D (\"E\")"
		}},
		"former name with hyphen": {"NS.INTERNIC.NET", "NS-1.INTERNIC.NET", func(rf *rootfile.RootFile) {
			rf.Servers[0].Formerly = "NS-1.INTERNIC.NET"
		}},
		"server without a comment": {"; OPERATED BY VERISIGN, INC.", ";", func(rf *rootfile.RootFile) {
			rf.Servers[1].OperatedBy = ""
		}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			expected := want()
			tt.change(expected)

			got, err := rootfile.Parse(strings.NewReader(strings.Replace(readFixture(t), tt.old, tt.replacement, 1)))
			if err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(got, expected) {
				t.Errorf("Parse() = %+v, want %+v", got, expected)
			}
		})
	}
}

func TestParseRejects(t *testing.T) {
	t.Parallel()

	data := readFixture(t)
	tests := map[string]string{
		"empty file":              "",
		"HTML page":               "<html><body>Maintenance</body></html>",
		"no version":              strings.Replace(data, "related version", "version", 1),
		"invalid date":            strings.Replace(data, "December 22", "Month 22", 1),
		"no servers":              before(data, "; FORMERLY"),
		"cut off before the AAAA": data[:strings.LastIndex(data, "J.ROOT-SERVERS.NET.")],
		"invalid IPv4 address":    strings.Replace(data, "198.41.0.4", "198.41.0.400", 1),
		"invalid IPv6 address":    strings.Replace(data, "2001:503:ba3e::2:30", "2001:503:ba3e::2::30", 1),
		"address of other server": strings.Replace(data, "\nJ.ROOT", "\nK.ROOT", 1),
	}
	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got, err := rootfile.Parse(strings.NewReader(content)); err == nil {
				t.Errorf("Parse() = %+v, want an error", got)
			}
		})
	}
}

func TestGet(t *testing.T) {
	t.Parallel()

	data := readFixture(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(data))
	})
	mux.HandleFunc("/error", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(data))
	})
	mux.HandleFunc("/interrupted", func(w http.ResponseWriter, _ *http.Request) {
		// the first server is complete, so only the length shows the interruption
		w.Header().Set("Content-Length", "100000")
		_, _ = w.Write([]byte(before(data, "; OPERATED BY")))
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	got, err := rootfile.Get(t.Context(), srv.Client(), srv.URL+"/ok")
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(got, want()) {
		t.Errorf("Get() = %+v, want %+v", got, want())
	}

	for _, path := range []string{"/error", "/interrupted"} {
		if got, err := rootfile.Get(t.Context(), srv.Client(), srv.URL+path); err == nil {
			t.Errorf("Get(%s) = %+v, want an error", path, got)
		}
	}
}
