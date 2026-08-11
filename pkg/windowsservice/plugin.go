// Package windowsservice implements a standalone SPIRE agent
// WorkloadAttestor plugin named "windows_service".
//
// It checks whether the attested process belongs to a Windows service and,
// if so, resolves the owning service name and emits a "service_name"
// selector. Processes that do not belong to a Windows service are
// attested successfully but produce no selectors.
//
// This plugin is only supported on Windows; see plugin_posix.go for the
// stub used when building for other platforms.
package windowsservice

import "fmt"

// PluginName is the name under which this plugin is registered with SPIRE.
const PluginName = "windows_service"

func makeSelectorValue(kind, value string) string {
	return fmt.Sprintf("%s:%s", kind, value)
}
