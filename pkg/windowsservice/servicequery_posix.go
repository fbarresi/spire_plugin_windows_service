//go:build !windows

package windowsservice

// serviceQuery is a no-op implementation of serviceQueryer used on
// non-Windows platforms, where the embedded windows.Plugin already fails
// Attest with Unimplemented before this is ever consulted.
type serviceQuery struct{}

func newServiceQuery() serviceQueryer {
	return &serviceQuery{}
}

func (q *serviceQuery) LookupServiceName(uint32) (string, bool, error) {
	return "", false, nil
}
