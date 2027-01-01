package services

import "strings"

// Hosts tells the hosts of the application itself from those of the spaces.
// They are normalized, as NormalizeHost returns them.
type Hosts struct {
	// Main is the host of APP_URL. Each subdomain of it can be that of a space.
	Main string
	// Remote is the host that another device uses locally, or empty (see
	// docs/remote-access.md). It shows what the main one does, but has no subdomains.
	Remote string
}

// IsMain reports whether the application itself answers on the normalized host.
func (h Hosts) IsMain(host string) bool {
	return host != "" && (host == h.Main || host == h.Remote)
}

// Subdomain returns what comes before the main host in the normalized host, and
// whether it is under the main host at all.
func (h Hosts) Subdomain(host string) (string, bool) {
	return strings.CutSuffix(host, "."+h.Main)
}

// NormalizeHost returns the form of a host, without its port, to compare and look up.
func NormalizeHost(host string) string {
	return strings.ToLower(strings.TrimSuffix(host, "."))
}
