//go:build windows

package windowsservice

import (
	"context"
	"os"
	"slices"
	"testing"

	"github.com/hashicorp/go-hclog"
	workloadattestorv1 "github.com/spiffe/spire-plugin-sdk/proto/spire/plugin/agent/workloadattestor/v1"
	configv1 "github.com/spiffe/spire-plugin-sdk/proto/spire/service/common/config/v1"
	"github.com/spiffe/spire/pkg/agent/plugin/workloadattestor/windows"
)

// fakeServiceQuery is a test double for serviceQueryer.
type fakeServiceQuery struct {
	name string
	ok   bool
	err  error
}

func (f *fakeServiceQuery) LookupServiceName(uint32) (string, bool, error) {
	return f.name, f.ok, f.err
}

func TestAttestAddsServiceNameSelector(t *testing.T) {
	p := New()
	p.SetLogger(hclog.NewNullLogger())
	p.q = &fakeServiceQuery{name: "MyService", ok: true}

	_, err := p.Configure(context.Background(), &configv1.ConfigureRequest{
		CoreConfiguration: &configv1.CoreConfiguration{TrustDomain: "example.org"},
		HclConfiguration: `discover_workload_path = false
workload_size_limit = 0`,
	})
	if err != nil {
		t.Fatalf("configure failed: %v", err)
	}

	resp, err := p.Attest(context.Background(), &workloadattestorv1.AttestRequest{Pid: int32(os.Getpid())})
	if err != nil {
		t.Fatalf("attest failed: %v", err)
	}

	if !slices.Contains(resp.SelectorValues, "service_name:MyService") {
		t.Fatalf("expected service_name selector, got: %v", resp.SelectorValues)
	}
}

func TestAttestWithoutService(t *testing.T) {
	p := New()
	p.SetLogger(hclog.NewNullLogger())
	p.q = &fakeServiceQuery{ok: false}

	_, err := p.Configure(context.Background(), &configv1.ConfigureRequest{
		CoreConfiguration: &configv1.CoreConfiguration{TrustDomain: "example.org"},
		HclConfiguration: `discover_workload_path = false
workload_size_limit = 0`,
	})
	if err != nil {
		t.Fatalf("configure failed: %v", err)
	}

	resp, err := p.Attest(context.Background(), &workloadattestorv1.AttestRequest{Pid: int32(os.Getpid())})
	if err != nil {
		t.Fatalf("attest failed: %v", err)
	}

	for _, sv := range resp.SelectorValues {
		if len(sv) >= len("service_name:") && sv[:len("service_name:")] == "service_name:" {
			t.Fatalf("did not expect service_name selector, got: %v", resp.SelectorValues)
		}
	}
}

// ensure windows.New is used consistently (sanity compile check)
var _ = windows.New
