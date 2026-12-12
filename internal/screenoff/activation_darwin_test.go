package screenoff

import "testing"

func TestSocketSpec(t *testing.T) {
	c := testConfig()
	c.Endpoints = append(c.Endpoints, Endpoint{"tailscale", "100.100.10.10", "100.64.0.0/10"})
	spec := socketSpec(c)
	if len(spec) != 2 {
		t.Fatal(spec)
	}
	for i, ep := range c.Endpoints {
		m, ok := spec[socketName(i)].(M)
		if !ok || m["SockNodeName"] != ep.IP || m["SockFamily"] != "IPv4" {
			t.Fatal(spec)
		}
	}
}

// Opt-in native integration: uses a separate, temporary launchd job and a
// localhost socket. No production service/configuration or display command.
