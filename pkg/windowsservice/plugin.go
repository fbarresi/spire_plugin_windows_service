// Package windowsservice implements a SPIRE agent WorkloadAttestor plugin
// named "windows_service" that extends SPIRE's built-in "windows"
// WorkloadAttestor plugin.
//
// It embeds the built-in windows.Plugin so that it shares the exact same
// configuration (discover_workload_path, workload_size_limit,
// disable_group_name_selectors) and produces the same base selectors
// (user_name, user_sid, group_name, group_sid, path, sha256). In addition,
// it checks whether the attested process belongs to a Windows service and,
// if so, resolves the service name and emits an extra "service_name"
// selector.
package windowsservice

import (
	"context"
	"fmt"

	"github.com/hashicorp/go-hclog"
	"github.com/spiffe/spire-plugin-sdk/pluginsdk"
	workloadattestorv1 "github.com/spiffe/spire-plugin-sdk/proto/spire/plugin/agent/workloadattestor/v1"
	"github.com/spiffe/spire/pkg/agent/plugin/workloadattestor/windows"
)

// PluginName is the name under which this plugin is registered with SPIRE.
const PluginName = "windows_service"

// Plugin implements the WorkloadAttestor plugin. It extends the built-in
// SPIRE "windows" WorkloadAttestor plugin.
type Plugin struct {
	// Plugin is the embedded built-in windows WorkloadAttestor plugin.
	// Embedding it means Configure, Validate and (by default) Attest are
	// all inherited so this plugin shares the exact same settings and base
	// attestation behavior as the built-in "windows" plugin.
	windows.Plugin

	log hclog.Logger
	q   serviceQueryer
}

// New creates a new windows_service WorkloadAttestor plugin.
func New() *Plugin {
	return &Plugin{
		Plugin: *windows.New(),
		q:      newServiceQuery(),
	}
}

// SetLogger is called by the framework when the plugin is loaded and
// provides the plugin with a logger wired up to SPIRE's logging facilities.
func (p *Plugin) SetLogger(log hclog.Logger) {
	p.log = log
	// The embedded windows.Plugin only implements NeedsLogger (i.e. has a
	// SetLogger method) on Windows; on other platforms it is a stub that
	// always returns Unimplemented, so there's nothing to forward the
	// logger to.
	if inner, ok := interface{}(&p.Plugin).(pluginsdk.NeedsLogger); ok {
		inner.SetLogger(log)
	}
}

// Attest implements the WorkloadAttestor Attest RPC. It first delegates to
// the embedded built-in windows plugin to compute the standard selectors,
// then, if the attested process is running as a Windows service, appends a
// "service_name" selector identifying the owning service.
func (p *Plugin) Attest(ctx context.Context, req *workloadattestorv1.AttestRequest) (*workloadattestorv1.AttestResponse, error) {
	resp, err := p.Plugin.Attest(ctx, req)
	if err != nil {
		return nil, err
	}

	serviceName, ok, err := p.q.LookupServiceName(uint32(req.Pid))
	if err != nil {
		if p.log != nil {
			p.log.Warn("Failed to determine whether process belongs to a Windows service", "pid", req.Pid, "error", err)
		}
		return resp, nil
	}
	if ok {
		resp.SelectorValues = append(resp.SelectorValues, makeSelectorValue("service_name", serviceName))
	}

	return resp, nil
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

func makeSelectorValue(kind, value string) string {
	return fmt.Sprintf("%s:%s", kind, value)
}
