//go:build windows

package windowsservice

import (
	"context"

	"github.com/hashicorp/go-hclog"
	workloadattestorv1 "github.com/spiffe/spire-plugin-sdk/proto/spire/plugin/agent/workloadattestor/v1"
	configv1 "github.com/spiffe/spire-plugin-sdk/proto/spire/service/common/config/v1"
)

// Plugin implements the WorkloadAttestor plugin.
type Plugin struct {
	workloadattestorv1.UnimplementedWorkloadAttestorServer
	configv1.UnimplementedConfigServer

	log hclog.Logger
	q   serviceQueryer
}

// New creates a new windows_service WorkloadAttestor plugin.
func New() *Plugin {
	return &Plugin{q: newServiceQuery()}
}

// SetLogger is called by the framework when the plugin is loaded and
// provides the plugin with a logger wired up to SPIRE's logging facilities.
func (p *Plugin) SetLogger(log hclog.Logger) {
	p.log = log
}

// Configure implements the ConfigServer Configure RPC. This plugin has no
// configuration of its own.
func (p *Plugin) Configure(context.Context, *configv1.ConfigureRequest) (*configv1.ConfigureResponse, error) {
	return &configv1.ConfigureResponse{}, nil
}

// Validate implements the ConfigServer Validate RPC. This plugin has no
// configuration of its own, so any configuration is considered valid.
func (p *Plugin) Validate(context.Context, *configv1.ValidateRequest) (*configv1.ValidateResponse, error) {
	return &configv1.ValidateResponse{Valid: true}, nil
}

// Attest implements the WorkloadAttestor Attest RPC. If the attested
// process is running as a Windows service, it returns a "service_name"
// selector identifying the owning service. If the process does not belong
// to a Windows service, no selectors are returned.
func (p *Plugin) Attest(_ context.Context, req *workloadattestorv1.AttestRequest) (*workloadattestorv1.AttestResponse, error) {
	serviceName, ok, err := p.q.LookupServiceName(uint32(req.Pid))
	if err != nil {
		if p.log != nil {
			p.log.Warn("Failed to determine whether process belongs to a Windows service", "pid", req.Pid, "error", err)
		}
		return &workloadattestorv1.AttestResponse{}, nil
	}

	var selectorValues []string
	if ok {
		selectorValues = append(selectorValues, makeSelectorValue("service_name", serviceName))
	}

	return &workloadattestorv1.AttestResponse{
		SelectorValues: selectorValues,
	}, nil
}

// serviceQueryer abstracts the lookup of the Windows service (if any) that
// owns a given process ID. It exists so tests can substitute a fake
// implementation.
type serviceQueryer interface {
	// LookupServiceName returns the name of the Windows service running
	// under the given process ID. ok is false if the process does not
	// belong to any Windows service.
	LookupServiceName(pid uint32) (name string, ok bool, err error)
}
