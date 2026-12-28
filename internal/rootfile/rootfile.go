// Package rootfile downloads and parses the named.root file of InterNIC.
package rootfile

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"regexp"
	"strings"
	"time"
)

// URL is the address of the named.root file.
const URL = "https://www.internic.net/domain/named.root"

var (
	lastUpdateReg  = regexp.MustCompile(`^;\s+last update:\s+(\w+ \d{1,2}, \d{4})`)
	zoneVersionReg = regexp.MustCompile(`^;\s+related version of root zone:\s+(\d+)`)
	formerlyReg    = regexp.MustCompile(`^;\s+FORMERLY\s+(\S+)`)
	operatedByReg  = regexp.MustCompile(`^;\s+OPERATED BY\s+(.+)`)
	nameReg        = regexp.MustCompile(`^\.\s+\d+\s+NS\s+(\w\.ROOT-SERVERS\.NET)`)
	addressReg     = regexp.MustCompile(`^(\w\.ROOT-SERVERS\.NET)\.\s+\d+\s+(A|AAAA)\s+(\S+)`)
)

// RootFile is the content of a named.root file.
type RootFile struct {
	// Version of the root zone
	Version string
	// LastUpdate is the date of the file as YYYY-MM-DD
	LastUpdate string
	Servers    []RootServer
}

// RootServer is one root server of the file.
type RootServer struct {
	Name       string
	Formerly   string
	OperatedBy string
	A          string
	AAAA       string
}

// Get downloads and parses the file.
func Get(ctx context.Context, client *http.Client, url string) (*RootFile, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download of %s: unexpected status %s", url, resp.Status)
	}

	rf, err := Parse(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("download of %s: %w", url, err)
	}

	return rf, nil
}

// Parse reads a named.root file. A file that is incomplete is an error: the
// result replaces a list that works.
func Parse(r io.Reader) (*RootFile, error) {
	var (
		res RootFile
		cur RootServer
	)

	// finish appends the current server, if there is one, and starts the next
	finish := func(next RootServer) {
		if cur.Name != "" {
			res.Servers = append(res.Servers, cur)
		}

		cur = next
	}

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()

		if m := lastUpdateReg.FindStringSubmatch(line); m != nil {
			date, err := time.Parse("January 2, 2006", m[1])
			if err != nil {
				return nil, fmt.Errorf("date of the last update: %w", err)
			}

			res.LastUpdate = date.Format(time.DateOnly)
		} else if m := zoneVersionReg.FindStringSubmatch(line); m != nil {
			res.Version = m[1]
		} else if m := formerlyReg.FindStringSubmatch(line); m != nil {
			finish(RootServer{Formerly: m[1]})
		} else if m := operatedByReg.FindStringSubmatch(line); m != nil {
			finish(RootServer{OperatedBy: strings.TrimSpace(m[1])})
		} else if m := nameReg.FindStringSubmatch(line); m != nil {
			if cur.Name != "" {
				// a server without a comment of its own
				finish(RootServer{})
			}

			cur.Name = m[1]
		} else if m := addressReg.FindStringSubmatch(line); m != nil {
			if m[1] != cur.Name {
				return nil, fmt.Errorf("address of %q follows the name %q", m[1], cur.Name)
			}

			if m[2] == "A" {
				cur.A = m[3]
			} else {
				cur.AAAA = m[3]
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	finish(RootServer{})

	if err := res.validate(); err != nil {
		return nil, err
	}

	return &res, nil
}

func (f *RootFile) validate() error {
	if f.Version == "" || f.LastUpdate == "" {
		return errors.New("no version or no date of the last update: not a named.root file")
	}

	if len(f.Servers) == 0 {
		return errors.New("no root servers found")
	}

	for _, s := range f.Servers {
		if ip, err := netip.ParseAddr(s.A); err != nil || !ip.Is4() {
			return fmt.Errorf("%s: invalid IPv4 address %q", s.Name, s.A)
		}

		if ip, err := netip.ParseAddr(s.AAAA); err != nil || !ip.Is6() {
			return fmt.Errorf("%s: invalid IPv6 address %q", s.Name, s.AAAA)
		}
	}

	return nil
}
