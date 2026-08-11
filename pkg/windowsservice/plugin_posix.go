//go:build !windows

package windowsservice

import (
	workloadattestorv1 "github.com/spiffe/spire-plugin-sdk/proto/spire/plugin/agent/workloadattestor/v1"
	configv1 "github.com/spiffe/spire-plugin-sdk/proto/spire/service/common/config/v1"
)

// Plugin is a stub implementation used on non-Windows platforms. Every RPC
// falls back to the embedded Unimplemented*Server behavior (returning a
// gRPC Unimplemented error), since this plugin is only supported on
// Windows.
type Plugin struct {
	workloadattestorv1.UnimplementedWorkloadAttestorServer
	configv1.UnimplementedConfigServer
}

// New creates a new windows_service WorkloadAttestor plugin stub.
func New() *Plugin {
	return &Plugin{}
}
