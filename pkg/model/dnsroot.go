// Package model contains the types that are used by the generated code.
package model

// DNSRoot is a list of root servers.
type DNSRoot struct {
	servers []*RootServer
	allA    []string
	allAAAA []string
}

// NewRoot creates the list from the servers.
func NewRoot(servers []*RootServer) *DNSRoot {
	allA := []string{}
	allAAAA := []string{}

	for _, s := range servers {
		if len(s.A) > 0 {
			allA = append(allA, s.A)
		}

		if len(s.AAAA) > 0 {
			allAAAA = append(allAAAA, s.AAAA)
		}
	}

	return &DNSRoot{
		servers: servers,
		allA:    allA,
		allAAAA: allAAAA,
	}
}

// AllServers returns all root servers.
func (dr *DNSRoot) AllServers() []*RootServer {
	return dr.servers
}

// AllA returns the IPv4 addresses of all root servers that have one.
func (dr *DNSRoot) AllA() []string {
	return dr.allA
}

// AllAAAA returns the IPv6 addresses of all root servers that have one.
func (dr *DNSRoot) AllAAAA() []string {
	return dr.allAAAA
}
