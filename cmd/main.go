// Command spire_plugin_windows_service is a SPIRE agent WorkloadAttestor
// plugin binary. It registers the "windows_service" plugin implemented in
// package windowsservice.
package main

import (
	"github.com/spiffe/spire-plugin-sdk/pluginmain"
	workloadattestorv1 "github.com/spiffe/spire-plugin-sdk/proto/spire/plugin/agent/workloadattestor/v1"
	configv1 "github.com/spiffe/spire-plugin-sdk/proto/spire/service/common/config/v1"

	"github.com/fbarresi/spire_plugin_windows_service/pkg/windowsservice"
)

func main() {
	p := windowsservice.New()
	pluginmain.Serve(
		workloadattestorv1.WorkloadAttestorPluginServer(p),
		configv1.ConfigServiceServer(p),
	)
}
