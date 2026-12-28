package model_test

import (
	"slices"
	"testing"

	"github.com/kwitsch/dnsroot/pkg/model"
)

func TestDNSRoot(t *testing.T) {
	t.Parallel()

	servers := []*model.RootServer{
		{Name: "both", A: "192.0.2.1", AAAA: "2001:db8::1"},
		{Name: "only A", A: "192.0.2.2"},
		{Name: "only AAAA", AAAA: "2001:db8::3"},
	}
	root := model.NewRoot(servers)

	if got := root.AllServers(); !slices.Equal(got, servers) {
		t.Errorf("AllServers() = %v, want %v", got, servers)
	}

	if got, want := root.AllA(), []string{"192.0.2.1", "192.0.2.2"}; !slices.Equal(got, want) {
		t.Errorf("AllA() = %v, want %v", got, want)
	}

	if got, want := root.AllAAAA(), []string{"2001:db8::1", "2001:db8::3"}; !slices.Equal(got, want) {
		t.Errorf("AllAAAA() = %v, want %v", got, want)
	}
}

func TestRootServerIP(t *testing.T) {
	t.Parallel()

	server := model.RootServer{A: "192.0.2.1", AAAA: "2001:db8::1"}
	if got := server.IPA().String(); got != server.A {
		t.Errorf("IPA() = %s, want %s", got, server.A)
	}

	if got := server.IPAAAA().String(); got != server.AAAA {
		t.Errorf("IPAAAA() = %s, want %s", got, server.AAAA)
	}

	empty := model.RootServer{}
	if a, aaaa := empty.IPA(), empty.IPAAAA(); a != nil || aaaa != nil {
		t.Errorf("addresses of an empty server = %v, %v, want nil", a, aaaa)
	}
}
