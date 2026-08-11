//go:build !windows

package windowsservice

import (
	"context"
	"testing"

	workloadattestorv1 "github.com/spiffe/spire-plugin-sdk/proto/spire/plugin/agent/workloadattestor/v1"
	configv1 "github.com/spiffe/spire-plugin-sdk/proto/spire/service/common/config/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestPosixStubIsUnimplemented(t *testing.T) {
	p := New()

	if _, err := p.Attest(context.Background(), &workloadattestorv1.AttestRequest{Pid: 1234}); status.Code(err) != codes.Unimplemented {
		t.Fatalf("expected Unimplemented from Attest, got: %v", err)
	}

	if _, err := p.Configure(context.Background(), &configv1.ConfigureRequest{}); status.Code(err) != codes.Unimplemented {
		t.Fatalf("expected Unimplemented from Configure, got: %v", err)
	}

	if _, err := p.Validate(context.Background(), &configv1.ValidateRequest{}); status.Code(err) != codes.Unimplemented {
		t.Fatalf("expected Unimplemented from Validate, got: %v", err)
	}
}
