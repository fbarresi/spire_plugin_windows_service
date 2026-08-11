//go:build windows

package windowsservice

import (
	"os/exec"
	"strconv"
	"strings"
	"testing"
)

// TestLookupServiceNameAgainstRunningService performs a real end-to-end
// check: it finds a currently running Win32 service and its owning PID via
// the "sc" command line tool (which does not require elevation to query),
// then verifies serviceQuery resolves the same service name from that PID
// using the SCM APIs directly.
func TestLookupServiceNameAgainstRunningService(t *testing.T) {
	out, err := exec.Command("sc", "queryex", "type=", "service", "state=", "all").Output()
	if err != nil {
		t.Skipf("skipping: could not run 'sc queryex': %v", err)
	}

	serviceName, pid, ok := parseFirstRunningService(string(out))
	if !ok {
		t.Skip("no running service with a PID was found via 'sc queryex'")
	}

	q := newServiceQuery()
	resolved, found, err := q.LookupServiceName(pid)
	if err != nil {
		t.Fatalf("LookupServiceName(%d) failed: %v", pid, err)
	}
	if !found {
		t.Fatalf("expected to resolve a service for pid %d (expected %q), got none", pid, serviceName)
	}
	if resolved != serviceName {
		t.Fatalf("resolved service name %q does not match expected %q for pid %d (process may host multiple services)", resolved, serviceName, pid)
	}

	t.Logf("pid %d -> service %q", pid, resolved)
}

// parseFirstRunningService parses the output of `sc queryex type= service
// state= all` and returns the SERVICE_NAME and PID of the first entry with
// STATE RUNNING and a non-zero PID.
func parseFirstRunningService(output string) (name string, pid uint32, ok bool) {
	var currentName string
	var isRunning bool

	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "SERVICE_NAME:"):
			currentName = strings.TrimSpace(strings.TrimPrefix(line, "SERVICE_NAME:"))
			isRunning = false
		case strings.HasPrefix(line, "STATE"):
			isRunning = strings.Contains(line, "RUNNING")
		case strings.HasPrefix(line, "PID"):
			parts := strings.Fields(line)
			if len(parts) < 3 || !isRunning {
				continue
			}
			p, convErr := strconv.ParseUint(parts[2], 10, 32)
			if convErr != nil || p == 0 {
				continue
			}
			return currentName, uint32(p), true
		}
	}
	return "", 0, false
}
