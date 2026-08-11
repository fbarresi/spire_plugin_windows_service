//go:build windows

package windowsservice

import (
	"context"
	"slices"
	"testing"

	"github.com/hashicorp/go-hclog"
	workloadattestorv1 "github.com/spiffe/spire-plugin-sdk/proto/spire/plugin/agent/workloadattestor/v1"
	configv1 "github.com/spiffe/spire-plugin-sdk/proto/spire/service/common/config/v1"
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

	_, err := p.Configure(context.Background(), &configv1.ConfigureRequest{})
	if err != nil {
		t.Fatalf("configure failed: %v", err)
	}

	resp, err := p.Attest(context.Background(), &workloadattestorv1.AttestRequest{Pid: 1234})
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

	_, err := p.Configure(context.Background(), &configv1.ConfigureRequest{})
	if err != nil {
		t.Fatalf("configure failed: %v", err)
	}

	resp, err := p.Attest(context.Background(), &workloadattestorv1.AttestRequest{Pid: 1234})
	if err != nil {
		t.Fatalf("attest failed: %v", err)
	}

	if len(resp.SelectorValues) != 0 {
		t.Fatalf("expected no selectors, got: %v", resp.SelectorValues)
	}
}

func TestAttestLookupError(t *testing.T) {
	p := New()
	p.SetLogger(hclog.NewNullLogger())
	p.q = &fakeServiceQuery{err: errBoom}

	resp, err := p.Attest(context.Background(), &workloadattestorv1.AttestRequest{Pid: 1234})
	if err != nil {
		t.Fatalf("attest should not fail on lookup error, got: %v", err)
	}
	if len(resp.SelectorValues) != 0 {
		t.Fatalf("expected no selectors on lookup error, got: %v", resp.SelectorValues)
	}
}

var errBoom = &boomError{}

type boomError struct{}

func (*boomError) Error() string { return "boom" }
